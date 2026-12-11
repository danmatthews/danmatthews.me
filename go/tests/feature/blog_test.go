package feature_test

import (
	"encoding/xml"
	"testing"

	"app/tests"
)

func TestBlogFiltersPagesAndPermalinks(t *testing.T) {
	client := tests.New(t)

	client.Get("/").AssertOK().AssertInertia("Index").AssertProp("pageTitle", "Welcome")
	client.Get("/?type=posts").AssertOK().AssertInertia("Index").AssertProp("type", "post").AssertProp("posts.total", 24)
	client.Get("/?type=links").AssertOK().AssertInertia("Index").AssertProp("type", "link").AssertProp("posts.total", 9)
	client.Get("/?type=posts&page=2").AssertOK().AssertInertia("Index").AssertProp("posts.current_page", 2)
	client.Get("/posts/nah-137ba").AssertOK().AssertInertia("Posts/Show").AssertProp("post.title", "Nah")
	client.Get("/posts/changed-137ba").AssertRedirect("/posts/nah-137ba")
	client.Get("/posts/missing-id").AssertNotFound()
	client.Get("/topics/not-a-topic").AssertNotFound()
	client.Get("/topics/laravel").AssertOK().AssertInertia("Topics/Show")
	for _, path := range []string{"/about", "/work", "/uses", "/minipainting"} {
		client.Get(path).AssertOK()
	}
	client.Get("/posts/nah-137ba/og").AssertOK().AssertSee("Nah")
	res := client.Get("/feed").AssertOK()
	var feed struct {
		Entries []struct {
			Title string `xml:"title"`
		} `xml:"entry"`
	}
	if err := xml.Unmarshal([]byte(res.Body), &feed); err != nil {
		t.Fatal(err)
	}
	if len(feed.Entries) != 33 {
		t.Fatalf("feed has %d entries, want 33", len(feed.Entries))
	}
}
