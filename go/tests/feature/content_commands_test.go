package feature_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"app/graphein"
	"app/tests"
	"go.laravel.com/config"
	"go.laravel.com/laraveltest"
	"gopkg.in/yaml.v3"
)

func TestContentAuthoringCreatesPortableFiles(t *testing.T) {
	c := tests.New(t)
	root := t.TempDir()
	if err := os.MkdirAll(filepath.Join(root, "content/posts"), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "content/links.json"), []byte("[]"), 0644); err != nil {
		t.Fatal(err)
	}
	cfg := config.From(c.Context())
	previous := cfg.App.BasePath
	cfg.App.BasePath = root
	defer func() { cfg.App.BasePath = previous }()
	c.Command("graphein:post", laraveltest.Answer("Title", "A title: with punctuation"), laraveltest.Answer("Excerpt", "Line: one"), laraveltest.Answer("Use today's date?", "no"), laraveltest.Answer("Date (YYYY-MM-DD)", "2026-05-02")).AssertSuccessful()
	data, err := os.ReadFile(filepath.Join(root, "content/posts/2026-05-02-a-title-with-punctuation.md"))
	if err != nil {
		t.Fatal(err)
	}
	parts := strings.SplitN(string(data), "---\n", 3)
	if len(parts) != 3 {
		t.Fatal("missing front matter")
	}
	var post graphein.Entry
	if err := yaml.Unmarshal([]byte(parts[1]), &post); err != nil {
		t.Fatal(err)
	}
	if post.Title != "A title: with punctuation" || post.Date != "2026-05-02 00:00:00" || post.ID == "" {
		t.Fatalf("unexpected metadata %+v", post)
	}
	c.Command("graphein:link", laraveltest.Answer("URL", "https://example.com/article"), laraveltest.Answer("Title", "A link"), laraveltest.Answer("Description", "A description"), laraveltest.Answer("Use today's date?", "no"), laraveltest.Answer("Date (YYYY-MM-DD)", "2026-04-03")).AssertSuccessful()
	c.Command("graphein:link", laraveltest.Answer("URL", "https://example.com/article"), laraveltest.Answer("This link already exists. Add it again?", "no")).AssertSuccessful()
	data, err = os.ReadFile(filepath.Join(root, "content/links.json"))
	if err != nil {
		t.Fatal(err)
	}
	var links []graphein.Entry
	if err = json.Unmarshal(data, &links); err != nil {
		t.Fatal(err)
	}
	if len(links) != 1 || links[0].URL != "https://example.com/article" || links[0].Date != "2026-04-03 00:00:00" {
		t.Fatalf("unexpected links %+v", links)
	}
}
