package site_test

import (
	"blog/internal/site"
	"encoding/xml"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"testing"

	"go.laravel.com/config"
	"go.laravel.com/laraveltest"
	"go.laravel.com/webtest"
)

func fixture(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	repo := config.Root()
	write := func(path, value string) {
		t.Helper()
		if err := os.MkdirAll(filepath.Dir(filepath.Join(root, path)), 0755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(root, path), []byte(value), 0644); err != nil {
			t.Fatal(err)
		}
	}
	settings, err := os.ReadFile(filepath.Join(repo, "content/site.json"))
	if err != nil {
		t.Fatal(err)
	}
	write("content/site.json", string(settings))
	write("content/about.md", "About **Dan**")
	write("content/gallery.md", "Miniature gallery")
	for i, title := range []string{"Older post", "Middle post", "Newer post"} {
		write(fmt.Sprintf("content/posts/%d.md", i), fmt.Sprintf("---\nid: p%d\ntitle: %s\nslug: post-%d\ndate: '2026-01-%02d 12:00:00'\ntopics: ['Go Lang', 'Laravel']\npublished: true\nexcerpt: 'A <quoted> & summary'\n---\n\n# Heading\n\n| A | B |\n|---|---|\n| 1 | 2 |\n\n- [x] Done\n\n~~Gone~~\n\n```php\necho 'hi';\n```\n", i, title, i, i+1))
	}
	write("content/posts/local.md", "---\nid: local1\ntitle: Secret local preview\nslug: secret\ndate: '2026-02-01 12:00:00'\nlocal_only: true\n---\nPrivate draft")
	write("content/links.json", `[{"url":"https://www.example.com/a","title":"Between posts","description":null,"date":"2026-01-02 18:00:00","topics":["Go Lang"]}]`)
	write("public/build/manifest.json", `{"resources/js/app.js":{"file":"app.js","isEntry":true},"resources/css/app.css":{"file":"app.css","isEntry":true}}`)
	for _, dir := range []string{"resources", "graphein"} {
		if err := os.Symlink(filepath.Join(repo, dir), filepath.Join(root, dir)); err != nil {
			t.Fatal(err)
		}
	}
	return root
}
func client(t *testing.T, root string) *laraveltest.Client {
	t.Helper()
	return laraveltest.New(t, site.Options(), laraveltest.Env(map[string]string{"APP_ENV": "testing", "APP_BASE_PATH": root, "APP_URL": "http://localhost", "APP_KEY": "base64:AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA=", "GO_STORAGE_PATH": filepath.Join(root, "storage/go"), "MANAGE_PASSWORD": "test-password", "GRAPHEIN_PER_PAGE": "2", "OTEL_SDK_DISABLED": "true"}))
}

func TestBlogPagesAndFeed(t *testing.T) {
	c := client(t, fixture(t))
	c.Get("/").AssertOK().AssertInertia("Index").AssertProp("posts.total", 4).AssertProp("posts.data.0.id", "p2").AssertProp("posts.data.1.type", "link")
	c.Get("/?type=posts&page=2").AssertOK().AssertProp("posts.total", 3).AssertProp("posts.data.0.id", "p0").AssertProp("type", "post")
	for _, filter := range []string{"links", "link"} {
		c.Get("/?type="+filter).AssertProp("posts.total", 1).AssertProp("posts.data.0.root_domain", "example.com")
	}
	c.Get("/?page=999").AssertOK().AssertProp("posts.data", []any{})
	c.Get("/?type=unknown").AssertProp("posts.total", 4)
	c.Get("/topics/go-lang").AssertInertia("Topics/Show").AssertProp("topic.count", 4)
	c.Get("/topics/missing").AssertNotFound()
	c.Get("/posts/outdated-p2").AssertRedirect("/posts/post-2-p2")
	c.Get("/posts/missing").AssertNotFound()
	c.Get("/posts/secret-local1").AssertNotFound()
	c.Get("/storage/opengraph/local1.png").AssertNotFound()
	page := c.Get("/posts/post-2-p2").AssertOK().AssertInertia("Posts/Show").AssertMeta("og:title", "Newer post")
	body := page.Prop[string]("post.content")
	for _, text := range []string{"<table>", "type=\"checkbox\"", "<del>Gone</del>", `class="phiki"`, `--phiki-dark-color`} {
		if !strings.Contains(body, text) {
			t.Errorf("missing Markdown feature %s", text)
		}
	}
	if !strings.Contains(page.Body, `application/ld+json`) {
		t.Error("missing server-rendered structured data")
	}
	for path, component := range map[string]string{"/about": "About/Index", "/work": "Work/Index", "/uses": "Uses/Index", "/minipainting": "Gallery/Index"} {
		c.Get(path).AssertOK().AssertInertia(component)
	}
	c.Get("/up").AssertOK()
	response := c.Get("/feed").AssertOK().AssertHeader("Content-Type", "application/atom+xml; charset=utf-8")
	var feed struct {
		Entries []struct {
			ID    string `xml:"id"`
			Title string `xml:"title"`
		} `xml:"entry"`
	}
	if err := xml.Unmarshal([]byte(response.Body), &feed); err != nil {
		t.Fatal(err)
	}
	if len(feed.Entries) != 4 || feed.Entries[0].ID != "p2" || feed.Entries[1].ID != "https://www.example.com/a" {
		t.Fatalf("wrong feed order or stable IDs: %+v", feed)
	}
}

func TestAuthoringCommandsCreateReadableContent(t *testing.T) {
	root := fixture(t)
	c := client(t, root)
	post := `graphein:post --title="A new post" --excerpt="A useful summary" --date=2026-03-01 --topics="Go Lang, Writing"`
	c.Command(post).AssertSuccessful()
	c.Command(post).AssertFailed() // Never overwrite an existing authored post.
	c.Command(`graphein:link --title="New link" --url=https://example.com/new --date=2026-03-02 --topics=Writing`).AssertSuccessful()
	c.Command(`graphein:link --title=Invalid --url=javascript:alert --date=2026-03-03`).AssertFailed()

	// A new process reloads the files written by the commands.
	restarted := client(t, root)
	restarted.Get("/?type=posts").AssertProp("posts.total", 4).AssertProp("posts.data.0.title", "A new post").AssertProp("posts.data.0.excerpt", "A useful summary")
	restarted.Get("/?type=links").AssertProp("posts.total", 2).AssertProp("posts.data.0.url", "https://example.com/new")
	restarted.Get("/topics/writing").AssertProp("topic.count", 2).AssertProp("posts.data.0.title", "New link")
}

func TestManagementAndGallery(t *testing.T) {
	root := fixture(t)
	c := client(t, root)
	c.Get("/manage/minipainting").AssertRedirect("/manage/login")
	c.Post("/manage/minipainting/photos", nil).AssertRedirect("/manage/login")
	c.Post("/manage/login", url.Values{"password": {"wrong"}}).AssertInvalid("password")
	c.Post("/manage/login", url.Values{"password": {"test-password"}}).AssertRedirect("/manage/minipainting").AssertCookiePresent("manage_go_remember")
	c.Get("/manage").AssertOK().AssertInertia("Manage/Index")
	upload := func(caption, date string) {
		t.Helper()
		c.Upload("/manage/minipainting/photos", url.Values{"caption": {caption}, "date": {date}}, webtest.FakeImage("image", "x.png", 300, 200)).AssertValid()
	}
	upload("November 10", "2026-11-10")
	upload("November 3", "2026-11-03")
	upload("November 20", "2026-11-20")
	page := c.Get("/manage/minipainting").AssertProp("photos.0.caption", "November 20").AssertProp("photos.1.caption", "November 10").AssertProp("photos.2.caption", "November 3")
	photos := page.Prop[[]site.Photo]("photos")
	c.Get("/storage/" + photos[0].File).AssertOK()
	c.PatchJSON("/manage/minipainting/photos/"+photos[2].ID, map[string]string{"caption": "November 15", "date": "2026-11-15"}).AssertValid()
	c.Get("/manage/minipainting").AssertProp("photos.1.caption", "November 15")
	c.PutJSON("/manage/minipainting/photos/order", map[string]any{"ids": []string{photos[1].ID, photos[2].ID, photos[0].ID}}).AssertValid()
	c.PatchJSON("/manage/minipainting/photos/"+photos[2].ID, map[string]string{"caption": "Recaptioned", "date": "2026-11-15"}).AssertValid()
	c.Get("/manage/minipainting").AssertProp("photos.0.id", photos[1].ID).AssertProp("photos.1.caption", "Recaptioned")
	c.PatchJSON("/manage/minipainting/photos/"+photos[0].ID, map[string]string{"date": "2026-02-30"}).AssertInvalid("date")
	c.Upload("/manage/minipainting/photos", nil, webtest.FakeFile("image", "evil.jpg", 12)).AssertInvalid("image")
	c.From("/manage/minipainting").Delete("/manage/minipainting/photos/" + photos[0].ID).AssertRedirectBack()
	c.Get("/storage/" + photos[0].File).AssertNotFound()
	c.Get("/minipainting").AssertProp("total", 2)
	c.Get("/minipainting.json").AssertOK().AssertJSONPath("photos.0.caption", "November 10")
	c.Post("/manage/logout", nil).AssertRedirect("/manage/login").AssertCookieExpired("manage_go_remember")
	c.Get("/manage").AssertRedirect("/manage/login")
	c.Get("/minipainting/login").AssertRedirect("/manage/login")
	c.Get("/minipainting/manage").AssertRedirect("/manage/minipainting")
	// Same-origin requests need no token; a forged cross-site request must fail.
	c.WithHeader("Sec-Fetch-Site", "cross-site").Post("/manage/login", url.Values{"password": {"test-password"}}).AssertForbidden()
}

func TestRememberPasswordRotationAndThrottle(t *testing.T) {
	root := fixture(t)
	c := client(t, root)
	response := c.Post("/manage/login", url.Values{"password": {"test-password"}}).AssertCookiePresent("manage_go_remember")
	token := response.Request.Session().Get("manage.token").(string)
	c.NewBrowser().WithCookie("manage_go_remember", token).Get("/manage").AssertOK()
	site.From(c.Context()).Password = "rotated"
	c.Get("/manage").AssertRedirect("/manage/login")
	c.NewBrowser().WithCookie("manage_go_remember", token).Get("/manage").AssertRedirect("/manage/login")
	site.From(c.Context()).Password = ""
	c.Post("/manage/login", url.Values{"password": {""}}).AssertInvalid("password")
	for range 3 {
		c.Post("/manage/login", url.Values{"password": {"wrong"}}).AssertInvalid("password")
	}
	c.Post("/manage/login", url.Values{"password": {"wrong"}}).AssertTooManyRequests()
}

func TestGalleryPaginationAndConcurrentUploads(t *testing.T) {
	c := client(t, fixture(t))
	c.Post("/manage/login", url.Values{"password": {"test-password"}})
	var wg sync.WaitGroup
	for i := range 17 {
		wg.Go(func() {
			c.Upload("/manage/minipainting/photos", url.Values{"caption": {fmt.Sprint(i)}, "date": {"2026-11-10"}}, webtest.FakeImage("image", "x.png", 3, 2)).AssertValid()
		})
	}
	wg.Wait()
	first := c.Get("/minipainting").AssertProp("total", 17).AssertProp("nextPage", 2)
	second := c.Get("/minipainting?page=2").AssertProp("nextPage", nil)
	a, b := first.Prop[[]site.Photo]("photos"), second.Prop[[]site.Photo]("photos")
	if len(a) != 15 || len(b) != 2 {
		t.Fatalf("wrong gallery page sizes %d/%d", len(a), len(b))
	}
	c.Get("/minipainting?page=999").AssertProp("photos", []any{})
}

func TestPhotoImportRejectsTraversalAndPreservesLocalPhotos(t *testing.T) {
	c := client(t, fixture(t))
	var origin string
	var unsafe atomic.Bool
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/minipainting.json" {
			file := "minipainting/remote.png"
			if unsafe.Load() {
				file = "../../.env"
			}
			fmt.Fprintf(w, `{"photos":[{"id":"remote","file":%q,"width":3,"height":2,"caption":"Remote","url":%q}]}`, file, origin+"/photo")
		} else {
			w.Write([]byte("fixture"))
		}
	}))
	defer server.Close()
	origin = server.URL
	c.Post("/manage/login", url.Values{"password": {"test-password"}})
	c.Upload("/manage/minipainting/photos", url.Values{"caption": {"Local"}}, webtest.FakeImage("image", "x.png", 3, 2))
	c.Command("minipainting:pull --from=" + origin).AssertSuccessful()
	c.Get("/minipainting").AssertProp("total", 2).AssertProp("photos.0.caption", "Remote").AssertProp("photos.1.caption", "Local")
	unsafe.Store(true)
	c.Command("minipainting:pull --from=" + origin).AssertFailed()
	c.Get("/minipainting").AssertProp("total", 2)
	unsafe.Store(false)
	c.Command("minipainting:pull --from=" + origin + " --prune").AssertSuccessful()
	c.Get("/minipainting").AssertProp("total", 1)
}
