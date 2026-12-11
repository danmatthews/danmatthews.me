package site

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/gosimple/slug"
	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/console"
	"gopkg.in/yaml.v3"
)

func commands() []laravel.Command {
	return []laravel.Command{buildContent{}, &newEntry{kind: "post"}, &newEntry{kind: "link"}, &pullPhotos{}}
}

type buildContent struct{}

func (buildContent) Name() string { return "graphein:build-posts" }
func (buildContent) Description() string {
	return "Validate content and generate every Open Graph image without PHP"
}
func (buildContent) Run(ctx context.Context, c *console.Console) error {
	s := From(ctx)
	count := 0
	for _, e := range s.Content.Entries {
		if e.Type == "post" {
			count++
		}
	}
	if err := generateOG(ctx, s.Content, config.From(ctx).App.BasePath, s.Photos.Root, config.From(ctx).App.URL); err != nil {
		return err
	}
	c.Infof("Built %d posts and %d links. Restart the Go server to load content changes.", count, len(s.Content.Entries)-count)
	return nil
}

type newEntry struct{ kind, title, excerpt, date, target, topics string }

func (n *newEntry) Name() string { return "graphein:" + n.kind }
func (n *newEntry) Description() string {
	return "Create a " + n.kind + " in the existing content format"
}
func (n *newEntry) Flags(f *flag.FlagSet) {
	f.StringVar(&n.title, "title", "", "Title (prompts when omitted)")
	f.StringVar(&n.excerpt, "excerpt", "", "Summary")
	f.StringVar(&n.date, "date", time.Now().Format("2006-01-02"), "Publication date, Y-m-d")
	f.StringVar(&n.topics, "topics", "", "Comma-separated topics")
	if n.kind == "link" {
		f.StringVar(&n.target, "url", "", "Link URL")
	}
}
func (n *newEntry) Run(ctx context.Context, c *console.Console) error {
	var err error
	if n.title == "" {
		n.title, err = c.Ask(ctx, "Title")
		if err != nil {
			return err
		}
	}
	if strings.TrimSpace(n.title) == "" {
		return fmt.Errorf("title is required")
	}
	date, err := time.Parse("2006-01-02", n.date)
	if err != nil {
		return err
	}
	topics := []string{}
	for _, v := range strings.Split(n.topics, ",") {
		if v = strings.TrimSpace(v); v != "" {
			topics = append(topics, v)
		}
	}
	root := config.From(ctx).App.BasePath
	if n.kind == "link" {
		if n.target == "" {
			n.target, err = c.Ask(ctx, "URL")
			if err != nil {
				return err
			}
		}
		u, err := url.Parse(n.target)
		if err != nil || u.Host == "" || (u.Scheme != "http" && u.Scheme != "https") {
			return fmt.Errorf("a valid HTTP(S) URL is required")
		}
		path := filepath.Join(root, "content/links.json")
		b, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		var links []map[string]any
		if err = json.Unmarshal(b, &links); err != nil {
			return err
		}
		for _, l := range links {
			if l["url"] == n.target {
				yes, err := c.Confirm(ctx, "This link already exists. Add it again?", false)
				if err != nil {
					return err
				}
				if !yes {
					return nil
				}
				break
			}
		}
		links = append(links, map[string]any{"title": n.title, "description": n.excerpt, "url": n.target, "date": date.Format("2006-01-02 15:04:05"), "topics": topics})
		b, err = json.MarshalIndent(links, "", "    ")
		if err != nil {
			return err
		}
		return atomicWrite(path, append(b, '\n'))
	}
	id := make([]byte, 3)
	if _, err = rand.Read(id); err != nil {
		return err
	}
	key := slug.Make(n.title)
	if key == "" {
		return fmt.Errorf("title must produce a nonempty slug")
	}
	metadata := map[string]any{"id": hex.EncodeToString(id)[:5], "title": n.title, "slug": key, "excerpt": n.excerpt, "date": date.Format("2006-01-02 15:04:05"), "topics": topics}
	b, err := yaml.Marshal(metadata)
	if err != nil {
		return err
	}
	path := filepath.Join(root, "content/posts", n.date+"-"+key+".md")
	file, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0644)
	if err != nil {
		return err
	}
	defer file.Close()
	_, err = fmt.Fprintf(file, "---\n%s---\n\n# %s\n\nWrite your post here.\n", b, n.title)
	if err == nil {
		c.Infof("Created %s", path)
	}
	return err
}

type pullPhotos struct {
	from  string
	prune bool
}

func (*pullPhotos) Name() string { return "minipainting:pull" }
func (*pullPhotos) Description() string {
	return "Copy gallery photos into the isolated Go storage directory"
}
func (p *pullPhotos) Flags(f *flag.FlagSet) {
	f.StringVar(&p.from, "from", "", "Source site's URL")
	f.BoolVar(&p.prune, "prune", false, "Remove local photos missing from source")
}
func (p *pullPhotos) Run(ctx context.Context, c *console.Console) error {
	if p.from == "" {
		p.from = os.Getenv("MINIPAINTING_SOURCE")
		if p.from == "" {
			p.from = "https://danmatthews.me"
		}
	}
	u, err := url.Parse(p.from)
	if err != nil || u.Host == "" || (u.Scheme != "http" && u.Scheme != "https") {
		return fmt.Errorf("invalid source URL")
	}
	client := &http.Client{Timeout: 30 * time.Second}
	fetch := func(target string, limit int64) ([]byte, error) {
		req, err := http.NewRequestWithContext(ctx, "GET", target, nil)
		if err != nil {
			return nil, err
		}
		res, err := client.Do(req)
		if err != nil {
			return nil, err
		}
		defer res.Body.Close()
		if res.StatusCode != 200 {
			return nil, fmt.Errorf("%s: HTTP %d", target, res.StatusCode)
		}
		b, err := io.ReadAll(io.LimitReader(res.Body, limit+1))
		if int64(len(b)) > limit {
			return nil, fmt.Errorf("response exceeds %d bytes", limit)
		}
		return b, err
	}
	b, err := fetch(strings.TrimRight(p.from, "/")+"/minipainting.json", 10<<20)
	if err != nil {
		return err
	}
	var remote struct {
		Photos []Photo `json:"photos"`
	}
	if err = json.Unmarshal(b, &remote); err != nil {
		return err
	}
	if remote.Photos == nil {
		return fmt.Errorf("source response is missing its photos array")
	}
	for _, photo := range remote.Photos {
		if !photoPath.MatchString(photo.File) {
			return fmt.Errorf("unsafe photo path %q", photo.File)
		}
		imageURL, err := url.Parse(photo.URL)
		if err != nil || imageURL.Host != u.Host || imageURL.Scheme != u.Scheme {
			return fmt.Errorf("photo URL must belong to the source site")
		}
	}
	store := From(ctx).Photos
	downloads := 0
	var gone []string
	err = store.change(func(local []Photo) ([]Photo, error) {
		seen := map[string]bool{}
		for i := range remote.Photos {
			photo := &remote.Photos[i]
			path := filepath.Join(store.Root, "public", photo.File)
			if _, err := os.Stat(path); os.IsNotExist(err) {
				data, err := fetch(photo.URL, 10<<20)
				if err != nil {
					return nil, err
				}
				if err = atomicWrite(path, data); err != nil {
					return nil, err
				}
				downloads++
			} else if err != nil {
				return nil, err
			}
			seen[photo.File] = true
			photo.URL = ""
			photo.Src = ""
		}
		for _, photo := range local {
			if !seen[photo.File] {
				if p.prune {
					gone = append(gone, photo.File)
				} else {
					remote.Photos = append(remote.Photos, photo)
				}
			}
		}
		return remote.Photos, nil
	})
	if err != nil {
		return err
	}
	for _, file := range gone {
		if err = os.Remove(filepath.Join(store.Root, "public", file)); err != nil && !os.IsNotExist(err) {
			return err
		}
	}
	c.Infof("Copied %d photos; %d photos in total.", downloads, len(remote.Photos))
	return nil
}
