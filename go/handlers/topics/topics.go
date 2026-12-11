package topics

import (
	"app/graphein"
	"app/handlers/posts"
	"app/services"
	"fmt"
	"github.com/gosimple/slug"
	"go.laravel.com/head"
	"go.laravel.com/inertia"
	"go.laravel.com/web"
	"strings"
)

func Show(r *web.Request) *web.Response {
	entries := []graphein.Entry{}
	name, key := "", r.PathValue("topic")
	for _, e := range services.From(r).Content.Entries {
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
	if page := r.Page(services.From(r).PerPage).Number; page > 1 {
		title += fmt.Sprintf(" (Page %d)", page)
	}
	head.Merge(r, head.Head{Title: title})
	return inertia.Render("Topics/Show", inertia.Props{"topic": map[string]any{"name": name, "slug": key, "count": len(entries)}, "posts": inertia.Scroll(posts.Paginate(r, entries)), "pageTitle": title})
}
