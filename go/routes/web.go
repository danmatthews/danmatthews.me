package routes

import (
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/middleware"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/handlers/dashboard"
	"app/handlers/feed"
	"app/handlers/gallery"
	"app/handlers/opengraph"
	"app/handlers/pages"
	"app/handlers/photographs"
	"app/handlers/photoorder"
	"app/handlers/posts"
	"app/handlers/sessions"
	"app/handlers/topics"
	"app/models"
)

func Web(route *routing.Router, cfg *config.Config) {
	route.Get("/", posts.Index).Name("home")
	route.Get("/posts/{post}", posts.Show).Name("posts.show")
	route.Get("/posts/{post}/og", opengraph.Show)
	route.Get("/topics/{topic}", topics.Show).Name("topics.show")
	for _, path := range []string{"/about", "/work", "/uses"} {
		route.Get(path, pages.Show)
	}
	route.Get("/feed", feed.Show)
	route.Get("/minipainting", gallery.Index)
	route.Get("/minipainting.json", gallery.Show)
	route.Get("/minipainting/login", func(*web.Request) *web.Response { return web.Redirect("/manage/login") })
	route.Get("/minipainting/manage", func(*web.Request) *web.Response { return web.Redirect("/manage/minipainting") })
	route.Get("/manage/login", sessions.Create).Name("login").Middleware(auth.RedirectIfAuthenticated{})
	route.Post("/manage/login", sessions.Store).Middleware(middleware.ThrottlePerMinute(5))
	route.Post("/manage/logout", sessions.Destroy)
	admin := route.Prefix("/manage").Middleware(auth.Authenticate{}, web.MiddlewareFunc(func(r *web.Request, next web.Next) *web.Response {
		if err := auth.Authorize(r, models.Manage); err != nil {
			return web.Fail(err)
		}
		return next(r)
	}))
	admin.Get("/", dashboard.Show).Name("dashboard")
	admin.Get("/minipainting", photographs.Index)
	admin.Post("/minipainting/photos", photographs.Store)
	admin.Put("/minipainting/photos/order", photoorder.Update)
	admin.Patch("/minipainting/photos/{id}", photographs.Update)
	admin.Delete("/minipainting/photos/{id}", photographs.Destroy)

	route.Fallback(func(*web.Request) *web.Response {
		return web.Abort(http.StatusNotFound)
	})
}
