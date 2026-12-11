package posts

import (
	"net/url"
	"strings"
	"time"

	"app/graphein"
	"app/services"
	"go.laravel.com/config"
	"go.laravel.com/date"
	"go.laravel.com/head"
	"go.laravel.com/inertia"
	"go.laravel.com/pagination"
	"go.laravel.com/web"
)

func Index(r *web.Request) *web.Response {
	query, err := r.Query[struct {
		Type string `json:"type"`
	}]()
	if err != nil {
		return web.Fail(err)
	}
	var filter any
	switch query.Type {
	case "post", "posts":
		filter = "post"
	case "link", "links":
		filter = "link"
	}
	c := services.From(r).Content
	entries := []graphein.Entry{}
	for _, e := range c.Entries {
		if filter == nil || e.Type == filter {
			entries = append(entries, e)
		}
	}
	head.Merge(r, head.Head{Title: "Welcome"})
	return inertia.Render("Index", inertia.Props{"posts": inertia.Scroll(Paginate(r, entries)), "type": filter, "pageTitle": "Welcome", "intro": c.Settings["posts"], "bio": c.Bio})
}

func Show(r *web.Request) *web.Response {
	e, failure := Resolve(r)
	if failure != nil {
		return failure
	}
	base := strings.TrimRight(config.From(r).App.URL, "/")
	image := base + "/storage/opengraph/" + e.ID + ".png"
	head.Merge(r, head.Head{Title: e.Title, Description: e.Excerpt, Type: "article", Meta: map[string]string{"og:title": e.Title, "twitter:title": e.Title}, Canonical: head.CanonicalURL(base + e.Path()), Images: []head.Image{{URL: image}}, Schemas: []head.Schema{article{e.Title, e.Excerpt, base + e.Path(), image, e.Published.Format(time.RFC3339), map[string]string{"@type": "Person", "name": "Dan Matthews"}}}})
	props := e.Props(base)
	props["content"], props["og_image"], props["reading_time"], props["updated"] = e.Content, image, graphein.ReadingTime(e.Content), e.Updated
	props["monthsAgo"] = date.Now(r).Sub(e.Published).Hours() / (24 * 30.436875)
	return inertia.Render("Posts/Show", inertia.Props{"post": props, "git_repo_url": services.From(r).Content.Settings["git_repo_url"]})
}

func Resolve(r *web.Request) (*graphein.Entry, *web.Response) {
	key := r.PathValue("post")
	parts := strings.Split(key, "-")
	for _, e := range services.From(r).Content.Entries {
		if e.Type == "post" && e.ID == parts[len(parts)-1] {
			if key != e.Slug+"-"+e.ID {
				return nil, web.Redirect(e.Path())
			}
			return &e, nil
		}
	}
	return nil, web.Abort(404)
}

func Paginate(r *web.Request, entries []graphein.Entry) *pagination.Paginator[map[string]any] {
	page := r.Page(services.From(r).PerPage)
	base := strings.TrimRight(config.From(r).App.URL, "/")
	page.URL, _ = url.Parse(base + r.URL.RequestURI())
	start := min(len(entries), page.Offset())
	end := start + min(page.Size, len(entries)-start)
	data := []map[string]any{}
	for _, e := range entries[start:end] {
		data = append(data, e.Props(base))
	}
	return pagination.New(data, len(entries), page).WithQueryString()
}

type article struct {
	Headline      string            `json:"headline"`
	Description   string            `json:"description,omitempty"`
	URL           string            `json:"url"`
	Image         string            `json:"image"`
	DatePublished string            `json:"datePublished"`
	Author        map[string]string `json:"author"`
}

func (article) SchemaType() string { return "BlogPosting" }
