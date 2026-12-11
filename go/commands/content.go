package commands

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"flag"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"time"

	"app/graphein"
	"app/services"
	"github.com/gosimple/slug"
	"go.laravel.com/config"
	"go.laravel.com/console"
	"go.laravel.com/date"
	"gopkg.in/yaml.v3"
)

type BuildPosts struct{ json bool }

func (*BuildPosts) Name() string            { return "graphein:build-posts" }
func (*BuildPosts) Description() string     { return "Validate content and generate Open Graph images" }
func (b *BuildPosts) Flags(f *flag.FlagSet) { f.BoolVar(&b.json, "json", false, "Emit a JSON result") }
func (b *BuildPosts) Run(ctx context.Context, c *console.Console) error {
	catalog := services.From(ctx).Content
	err := graphein.GenerateOG(ctx, catalog)
	count := 0
	for _, e := range catalog.Entries {
		if e.Type == "post" {
			count++
		}
	}
	if b.json {
		failures := []string{}
		if err != nil {
			failures = append(failures, err.Error())
		}
		data, _ := json.Marshal(map[string]any{"posts_built": count, "failures": failures})
		c.Line(string(data))
	} else if err == nil {
		c.Successf("Built %d posts. Restart the server after editing content.", count)
	}
	return err
}

type NewPost struct{}

func (*NewPost) Name() string        { return "graphein:post" }
func (*NewPost) Description() string { return "Create a Markdown post with front matter" }
func (*NewPost) Run(ctx context.Context, c *console.Console) error {
	title, err := c.Ask(ctx, "Title", console.Required())
	if err != nil {
		return err
	}
	excerpt, err := c.Ask(ctx, "Excerpt")
	if err != nil {
		return err
	}
	published, err := publicationDate(ctx, c)
	if err != nil {
		return err
	}
	key := slug.Make(title)
	if key == "" {
		return fmt.Errorf("title must produce a non-empty slug")
	}
	metadata := map[string]any{"id": fmt.Sprintf("%x", rand.Text()[:5]), "title": title, "slug": key, "excerpt": excerpt, "date": published.Format("2006-01-02 15:04:05")}
	front, err := yaml.Marshal(metadata)
	if err != nil {
		return err
	}
	path := filepath.Join(config.From(ctx).App.BasePath, "content/posts", published.Format("2006-01-02")+"-"+key+".md")
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0644)
	if err != nil {
		return err
	}
	defer f.Close()
	_, err = fmt.Fprintf(f, "---\n%s---\n# %s\n\nWrite your post here.\n", front, title)
	if err == nil {
		c.Successf("Created %s", path)
	}
	return err
}

type NewLink struct{}

func (*NewLink) Name() string        { return "graphein:link" }
func (*NewLink) Description() string { return "Add a link to content/links.json" }
func (*NewLink) Run(ctx context.Context, c *console.Console) error {
	target, err := c.Ask(ctx, "URL", console.Required(), console.Validate(func(value string) error {
		u, e := url.Parse(value)
		if e != nil || u.Host == "" || (u.Scheme != "http" && u.Scheme != "https") {
			return fmt.Errorf("enter an HTTP or HTTPS URL")
		}
		return nil
	}))
	if err != nil {
		return err
	}
	path := filepath.Join(config.From(ctx).App.BasePath, "content/links.json")
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	var links []map[string]any
	if err = json.Unmarshal(data, &links); err != nil {
		return err
	}
	for _, link := range links {
		if link["url"] == target {
			ok, err := c.Confirm(ctx, "This link already exists. Add it again?", false)
			if err != nil || !ok {
				return err
			}
			break
		}
	}
	title, err := c.Ask(ctx, "Title", console.Required())
	if err != nil {
		return err
	}
	description, err := c.Ask(ctx, "Description")
	if err != nil {
		return err
	}
	published, err := publicationDate(ctx, c)
	if err != nil {
		return err
	}
	links = append(links, map[string]any{"url": target, "title": title, "description": description, "date": published.Format("2006-01-02 15:04:05")})
	data, err = json.MarshalIndent(links, "", "    ")
	if err != nil {
		return err
	}
	if err = os.WriteFile(path, append(data, '\n'), 0644); err != nil {
		return err
	}
	c.Success("Link saved. Restart the server to reload content.")
	return nil
}

func publicationDate(ctx context.Context, c *console.Console) (time.Time, error) {
	today, err := c.Confirm(ctx, "Use today's date?", true)
	if err != nil {
		return time.Time{}, err
	}
	if today {
		return date.Now(ctx), nil
	}
	value, err := c.Ask(ctx, "Date (YYYY-MM-DD)", console.Required(), console.Validate(func(s string) error { _, e := time.Parse("2006-01-02", s); return e }))
	if err != nil {
		return time.Time{}, err
	}
	return time.Parse("2006-01-02", value)
}
