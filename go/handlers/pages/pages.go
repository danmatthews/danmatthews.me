package pages

import (
	"app/services"
	"go.laravel.com/head"
	"go.laravel.com/inertia"
	"go.laravel.com/web"
)

func Show(r *web.Request) *web.Response {
	c := services.From(r).Content
	switch r.URL.Path {
	case "/about":
		head.Merge(r, head.Head{Title: "About"})
		return inertia.Render("About/Index", inertia.Props{"about": c.About, "resume": c.Settings["job_history"]})
	case "/work":
		head.Merge(r, head.Head{Title: "Work"})
		w := c.Settings["work"].(map[string]any)
		return inertia.Render("Work/Index", inertia.Props{"currentPosition": w["current_position"], "openSource": w["open_source"], "everythingElse": w["everything_else"]})
	default:
		head.Merge(r, head.Head{Title: "Uses"})
		return inertia.Render("Uses/Index")
	}
}
