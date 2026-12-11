package site

import (
	"encoding/xml"
	"fmt"
	"net/url"
	"strings"
	"time"

	"github.com/gosimple/slug"
	"go.laravel.com/head"
	"go.laravel.com/inertia"
	"go.laravel.com/pagination"
	"go.laravel.com/web"
)

func paginate(r *web.Request, entries []Entry) any {
	page := r.Page(From(r).PerPage)
	page.URL, _ = url.Parse(baseURL(r) + r.URL.RequestURI())
	start := min(len(entries), page.Offset())
	end := start + min(page.Size, len(entries)-start)
	data := []map[string]any{}
	for _, e := range entries[start:end] {
		data = append(data, e.Props(baseURL(r)))
	}
	return pagination.New(data, len(entries), page).WithQueryString()
}

func home(r *web.Request) *web.Response {
	kind := r.URL.Query().Get("type")
	var filter any
	switch kind {
	case "post", "posts":
		filter = "post"
	case "link", "links":
		filter = "link"
	}
	c := From(r).Content
	entries := []Entry{}
	for _, e := range c.Entries {
		if filter == nil || e.Type == filter {
			entries = append(entries, e)
		}
	}
	head.Merge(r, head.Head{Title: "Welcome"})
	return inertia.Render("Index", inertia.Props{"posts": inertia.Scroll(paginate(r, entries)), "type": filter, "pageTitle": "Welcome", "intro": c.Settings["posts"], "bio": c.Bio})
}

func topic(r *web.Request) *web.Response {
	entries := []Entry{}
	name, key := "", r.PathValue("topic")
	for _, e := range From(r).Content.Entries {
		for _, topic := range e.Topics {
			if strings.TrimSpace(topic) != "" && slug.Make(strings.TrimSpace(topic)) == key {
				if name == "" {
					name = strings.TrimSpace(topic)
				}
				entries = append(entries, e)
			}
		}
	}
	if name == "" {
		return web.Abort(404)
	}
	title := "#" + name
	if page := r.Page(10).Number; page > 1 {
		title += fmt.Sprintf(" (Page %d)", page)
	}
	head.Merge(r, head.Head{Title: title})
	return inertia.Render("Topics/Show", inertia.Props{"topic": map[string]any{"name": name, "slug": key, "count": len(entries)}, "posts": inertia.Scroll(paginate(r, entries)), "pageTitle": title})
}

func resolvePost(r *web.Request) (*Entry, *web.Response) {
	key := r.PathValue("post")
	parts := strings.Split(key, "-")
	for _, e := range From(r).Content.Entries {
		if e.Type == "post" && e.ID == parts[len(parts)-1] {
			if key != e.Slug+"-"+e.ID {
				return nil, web.Redirect(e.Path())
			}
			return &e, nil
		}
	}
	return nil, web.Abort(404)
}

type articleSchema struct {
	Headline      string            `json:"headline"`
	Description   string            `json:"description,omitempty"`
	URL           string            `json:"url"`
	Image         string            `json:"image"`
	DatePublished string            `json:"datePublished"`
	Author        map[string]string `json:"author"`
}

func (articleSchema) SchemaType() string { return "BlogPosting" }

func post(r *web.Request) *web.Response {
	e, failure := resolvePost(r)
	if failure != nil {
		return failure
	}
	base := baseURL(r)
	image := base + "/storage/opengraph/" + e.ID + ".png"
	head.Merge(r, head.Head{Title: e.Title, Description: e.Excerpt, Type: "article", Meta: map[string]string{"og:title": e.Title, "twitter:title": e.Title}, Canonical: head.CanonicalURL(base + e.Path()), Images: []head.Image{{URL: image}}, Schemas: []head.Schema{articleSchema{e.Title, e.Excerpt, base + e.Path(), image, e.Published.Format(time.RFC3339), map[string]string{"@type": "Person", "name": "Dan Matthews"}}}})
	p := e.Props(base)
	p["content"], p["og_image"], p["reading_time"], p["updated"] = e.Content, image, readingTime(e.Content), e.Updated
	p["monthsAgo"] = time.Since(e.Published).Hours() / (24 * 30.436875)
	return inertia.Render("Posts/Show", inertia.Props{"post": p, "git_repo_url": From(r).Content.Settings["git_repo_url"]})
}

type atomLink struct {
	Href string `xml:"href,attr"`
	Rel  string `xml:"rel,attr,omitempty"`
}
type atomText struct {
	Type  string `xml:"type,attr"`
	Value string `xml:",chardata"`
}
type atomAuthor struct {
	Name  string `xml:"name"`
	Email string `xml:"email"`
}
type atomCategory struct {
	Term string `xml:"term,attr"`
}
type atomEntry struct {
	ID       string       `xml:"id"`
	Title    string       `xml:"title"`
	Updated  string       `xml:"updated"`
	Link     atomLink     `xml:"link"`
	Summary  atomText     `xml:"summary"`
	Author   atomAuthor   `xml:"author"`
	Category atomCategory `xml:"category"`
}
type atomFeed struct {
	XMLName xml.Name    `xml:"http://www.w3.org/2005/Atom feed"`
	ID      string      `xml:"id"`
	Title   string      `xml:"title"`
	Updated string      `xml:"updated"`
	Link    atomLink    `xml:"link"`
	Entries []atomEntry `xml:"entry"`
}

func feed(r *web.Request) *web.Response {
	f := atomFeed{ID: baseURL(r) + "/feed", Title: "Dan Matthews", Link: atomLink{baseURL(r) + "/feed", "self"}, Updated: time.Now().UTC().Format(time.RFC3339)}
	for _, e := range From(r).Content.Entries {
		id, target, category, summary := e.ID, baseURL(r)+e.Path(), "Post", e.Excerpt
		if e.Type == "link" {
			id, target, category = e.URL, e.URL, "Link"
			if summary == "" {
				summary = "A link to " + e.Props(baseURL(r))["root_domain"].(string) + "."
			}
		}
		f.Entries = append(f.Entries, atomEntry{id, e.Title, e.Published.Format(time.RFC3339), atomLink{target, "alternate"}, atomText{"html", summary}, atomAuthor{"Dan Matthews", "dan@danmatthews.me"}, atomCategory{category}})
	}
	if len(f.Entries) > 0 {
		f.Updated = f.Entries[0].Updated
	}
	b, err := xml.MarshalIndent(f, "", "  ")
	if err != nil {
		return web.Fail(err)
	}
	return web.Text(xml.Header+string(b)).WithHeader("Content-Type", "application/atom+xml; charset=utf-8")
}
