package feature_test

import (
	"net/url"
	"testing"

	"app/database/factories"
	"app/photos"
	"app/services"
	"app/tests"
	"go.laravel.com/laraveltest"
	"go.laravel.com/webtest"
)

func TestManagementLoginRotationAndDisable(t *testing.T) {
	c := tests.New(t)
	s := services.From(c.Context())
	s.ManagePassword = "test-manager-password"
	c.Command("manage:sync").AssertSuccessful()
	c.Get("/manage").AssertRedirect("/manage/login")
	c.Post("/manage/login", url.Values{"password": {"wrong"}}).AssertInvalid("password")
	c.Post("/manage/login", url.Values{"password": {s.ManagePassword}}).AssertRedirect("/manage")
	c.Get("/manage").AssertOK()
	s.ManagePassword = "rotated-manager-password"
	c.Command("manage:sync").AssertSuccessful()
	c.Get("/manage").AssertRedirect("/manage/login")
	c.Post("/manage/login", url.Values{"password": {s.ManagePassword}}).AssertRedirect("/manage")
	c.Post("/manage/logout", nil).AssertRedirect("/manage/login")
	c.Get("/manage").AssertRedirect("/manage/login")
	s.ManagePassword = ""
	c.Command("manage:sync").AssertSuccessful()
	c.Post("/manage/login", url.Values{"password": {"rotated-manager-password"}}).AssertInvalid("password")
}

func TestGalleryManagementRequiresManager(t *testing.T) {
	c := tests.New(t)
	c.Post("/manage/minipainting/photos", nil).AssertRedirect("/manage/login")
	u := c.Create(factories.User)
	c.ActingAs(&u).Get("/manage/minipainting").AssertForbidden()
	c.ActingAs(&u).Delete("/manage/minipainting/photos/anything").AssertForbidden()
}

func TestGalleryUploadEditReorderDelete(t *testing.T) {
	c := tests.New(t, laraveltest.FakeDisk("local"), laraveltest.FakeDisk("public"))
	services.From(c.Context()).ManagePassword = "test-manager-password"
	c.Command("manage:sync").AssertSuccessful()
	c.Post("/manage/login", url.Values{"password": {"test-manager-password"}}).AssertRedirect("/manage")
	c.Upload("/manage/minipainting/photos", nil, webtest.FakeFile("image", "bad.png", 1)).AssertInvalid("image")
	c = c.WithoutRedirects()
	c.Upload("/manage/minipainting/photos", url.Values{"date": {"2026-05-01"}, "caption": {"First"}}, webtest.FakeImage("image", "first.png", 640, 480)).AssertStatus(302)
	c.Upload("/manage/minipainting/photos", url.Values{"date": {"2026-04-01"}, "caption": {"Second"}}, webtest.FakeImage("image", "second.png", 300, 600)).AssertStatus(302)
	items, err := photos.All(c.Context())
	if err != nil {
		t.Fatal(err)
	}
	if len(items) != 2 || items[0].Caption != "First" || items[1].Width != 300 {
		t.Fatalf("unexpected photos: %+v", items)
	}
	first, second := items[0].ID, items[1].ID
	c.PutJSON("/manage/minipainting/photos/order", map[string]any{"ids": []string{second, first}}).AssertStatus(302)
	c.Get("/manage/minipainting").AssertOK().AssertInertia("Manage/MiniPainting").AssertProp("photos.0.id", second)
	c.PatchJSON("/manage/minipainting/photos/"+first, map[string]any{"caption": "Updated", "date": "2027-01-01"}).AssertStatus(302)
	c.Get("/manage/minipainting").AssertInertia("Manage/MiniPainting").AssertProp("photos.0.caption", "Updated")
	c.Get("/minipainting.json").AssertOK().AssertSee("Updated")
	c.Delete("/manage/minipainting/photos/" + first).AssertStatus(302)
	items, err = photos.All(c.Context())
	if err != nil {
		t.Fatal(err)
	}
	if len(items) != 1 || items[0].ID != second {
		t.Fatalf("delete left %+v", items)
	}
}
