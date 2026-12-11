package dashboard

import (
	"app/photos"
	"fmt"
	"go.laravel.com/head"
	"go.laravel.com/inertia"
	"go.laravel.com/web"
)

func Show(r *web.Request) *web.Response {
	head.Merge(r, head.Head{Title: "Manage"})
	items, err := photos.All(r)
	if err != nil {
		return web.Fail(err)
	}
	summary := fmt.Sprintf("%d photos", len(items))
	if len(items) == 1 {
		summary = "1 photo"
	}
	return inertia.Render("Manage/Index", inertia.Props{"sections": []map[string]string{{"title": "Miniature painting", "description": "Upload, caption and reorder gallery photos.", "summary": summary, "url": "/manage/minipainting"}}})
}
