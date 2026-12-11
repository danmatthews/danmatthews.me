package gallery

import (
	"app/photos"
	"app/services"
	"go.laravel.com/head"
	"go.laravel.com/inertia"
	"go.laravel.com/web"
)

func Index(r *web.Request) *web.Response {
	items, err := photos.WithURLs(r)
	if err != nil {
		return web.Fail(err)
	}
	page := r.Page(15)
	start := min(len(items), page.Offset())
	end := start + min(15, len(items)-start)
	var next any
	if end < len(items) {
		next = page.Number + 1
	}
	head.Merge(r, head.Head{Title: "Gallery"})
	return inertia.Render("Gallery/Index", inertia.Props{"intro": services.From(r).Content.Gallery, "photos": inertia.Merge(items[start:end]), "total": len(items), "nextPage": next})
}

func Show(r *web.Request) *web.Response {
	items, err := photos.WithURLs(r)
	if err != nil {
		return web.Fail(err)
	}
	for i := range items {
		items[i].URL = items[i].Src
		items[i].Src = ""
	}
	return web.JSON(map[string]any{"photos": items})
}
