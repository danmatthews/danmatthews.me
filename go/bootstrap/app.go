package bootstrap

import (
	laravel "go.laravel.com"
	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/db"
	"go.laravel.com/db/sqlite"
	"go.laravel.com/head"
	"go.laravel.com/inertia"
	"go.laravel.com/web"
	"strings"

	"app/commands"
	"app/database/migrations"
	"app/database/schema"
	"app/database/seeders"
	"app/jobs"
	"app/listeners"
	"app/models"
	"app/resources"
	"app/routes"
	"app/services"
)

func Options() laravel.Options {
	return laravel.Options{
		Configure: func(cfg *config.Config, env *config.Env) {
			cfg.Session.Cookie = "blog_go_session"
			if strings.HasPrefix(cfg.App.URL, "https://") {
				cfg.Session.Secure = config.SecureAlways
			}
		},
		Routes: laravel.Routes{
			Web:      routes.Web,
			API:      routes.API,
			Channels: routes.Channels,
			Health:   "/up",
		},
		Middleware: func(m *laravel.Middleware, cfg *config.Config) {
			m.Proxies = config.ReadEnv(cfg.App.BasePath).List("TRUSTED_PROXIES")
			m.Web.Append(auth.Session[models.User]{})

			m.Web.Append(inertia.Middleware{
				Share:     share,
				ErrorPage: "Error",
			})
		},
		Views: resources.Views,

		Drivers:    []db.Driver{sqlite.Driver},
		Migrations: migrations.All,
		Schema:     schema.Dumps,
		Seeders:    seeders.All,

		Commands:  commands.All,
		Schedule:  commands.Schedule,
		Listeners: listeners.All,
		Jobs:      jobs.All,

		Services: laravel.BuildServices(services.New),
		Head:     head.Config{Defaults: head.Head{Title: "Dan Matthews", TitleTemplate: "%s | Dan Matthews", Description: "Dan Matthews is a full stack PHP and JS developer based in Carlisle in the UK.", TwitterCard: "summary_large_image", SiteName: "Dan Matthews", Feeds: []head.Feed{head.Atom("/feed", "Dan Matthews")}}},
	}
}

func share(r *web.Request) (inertia.Props, error) {
	s := services.From(r).Content.Settings
	base := strings.TrimRight(config.From(r).App.URL, "/")
	nav := []map[string]any{}
	for _, raw := range s["navigation"].([]any) {
		item := raw.(map[string]any)
		target := item["url"].(string)
		path := "/" + strings.Trim(target, "/")
		external := item["external"].(bool)
		active := r.URL.Path == path || path == "/" && strings.HasPrefix(r.URL.Path, "/posts/")
		if !external {
			target = base + path
		}
		nav = append(nav, map[string]any{"title": item["title"], "url": target, "external": external, "active": active && !external})
	}
	manage := r.URL.Path == "/manage" || strings.HasPrefix(r.URL.Path, "/manage/")
	canonical := base + r.URL.RequestURI()
	meta := head.Head{Canonical: head.CanonicalURL(canonical)}
	if manage {
		meta.Robots = "noindex, nofollow"
	}
	head.Merge(r, meta)
	return inertia.Props{
		"name":    config.From(r).App.Name,
		"status":  r.Session().Get("status"),
		"appName": "Dan Matthews", "navigation": nav, "socialLinks": s["social-links"], "canonical": canonical, "manage": manage,
	}, nil
}
