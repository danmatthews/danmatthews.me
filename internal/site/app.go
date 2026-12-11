package site

import (
	"context"
	"embed"
	"fmt"
	"io/fs"
	"path/filepath"
	"strings"

	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/head"
	"go.laravel.com/inertia"
	"go.laravel.com/middleware"
	"go.laravel.com/routing"
	"go.laravel.com/vite"
	"go.laravel.com/web"
)

//go:embed views/*.html
var views embed.FS

type Site struct {
	Content  *Catalog
	Photos   *PhotoStore
	Password string
	PerPage  int
}

func From(ctx context.Context) *Site { return laravel.ServicesOf[*Site](ctx) }

func Options() laravel.Options {
	templates, _ := fs.Sub(views, "views")
	env := config.ReadEnv(config.Root())
	return laravel.Options{
		Env:   env.With(map[string]string{"LOG_CHANNEL": env.String("GO_LOG_CHANNEL", "stderr"), "DB_CONNECTION": ""}),
		Views: templates,
		Configure: func(cfg *config.Config, env *config.Env) {
			// PHP and Go can run side by side without sharing sessions or databases.
			cfg.Session.Driver = env.String("GO_SESSION_DRIVER", "cookie")
			cfg.Session.Cookie = "blog_go_session"
			if strings.HasPrefix(cfg.App.URL, "https://") {
				cfg.Session.Secure = config.SecureAlways
			}
			cfg.Cache.Store = env.String("GO_CACHE_STORE", "memory")
			cfg.Database.URL = ""
			cfg.Queue.Default = "sync"
			root := env.String("GO_STORAGE_PATH", filepath.Join(cfg.App.BasePath, "storage/go"))
			cfg.Filesystems.Disks = map[string]config.Disk{
				"local":  config.LocalDisk{Root: root},
				"public": config.LocalDisk{Root: filepath.Join(root, "public")},
			}
			// PHP's Blade files live in resources/views; use the embedded Go views.
			cfg.App.Debug = false
		},
		Services: laravel.BuildServices(func(env *config.Env, app *laravel.App) Site {
			// The PHP development server owns public/hot. Go serves the built assets.
			vite.From(app.Context(context.Background())).HotFile = filepath.Join(app.Config().App.BasePath, "public/go-hot")
			catalog, err := LoadContent(app.Config().App.BasePath, string(app.Config().App.Env))
			if err != nil {
				panic(fmt.Errorf("load blog content: %w", err))
			}
			root := env.String("GO_STORAGE_PATH", filepath.Join(app.Config().App.BasePath, "storage/go"))
			return Site{Content: catalog, Photos: &PhotoStore{Root: root}, Password: env.String("MANAGE_PASSWORD", env.String("MINIPAINTING_PASSWORD", "")), PerPage: max(1, env.Int("GRAPHEIN_PER_PAGE", 10))}
		}),
		Middleware: func(m *laravel.Middleware, cfg *config.Config) {
			m.Proxies = env.List("GO_TRUSTED_PROXIES")
			m.Web.Append(inertia.Middleware{Share: share})
		},
		Routes:   laravel.Routes{Health: "/up", Web: routes},
		Commands: commands(),
		Head:     head.Config{Defaults: head.Head{Title: "Dan Matthews", TitleTemplate: "%s | Dan Matthews", Description: "Dan Matthews is a full stack PHP and JS developer based in Carlisle in the UK.", TwitterCard: "summary_large_image", SiteName: "Dan Matthews", Feeds: []head.Feed{head.Atom("/feed", "Dan Matthews")}}},
	}
}

func routes(route *routing.Router, cfg *config.Config) {
	route.Get("/", home)
	route.Get("/posts/{post}", post)
	route.Get("/posts/{post}/og", ogPage)
	route.Get("/topics/{topic}", topic)
	route.Get("/about", func(r *web.Request) *web.Response {
		c := From(r).Content
		return inertia.Render("About/Index", inertia.Props{"about": c.About, "resume": c.Settings["job_history"]})
	})
	route.Get("/work", func(r *web.Request) *web.Response {
		w := From(r).Content.Settings["work"].(map[string]any)
		return inertia.Render("Work/Index", inertia.Props{"currentPosition": w["current_position"], "openSource": w["open_source"], "everythingElse": w["everything_else"]})
	})
	route.Get("/uses", func(r *web.Request) *web.Response { return inertia.Render("Uses/Index") })
	route.Get("/feed", feed)
	route.Get("/minipainting", gallery)
	route.Get("/minipainting.json", galleryJSON)
	route.Get("/storage/minipainting/{file}", photoFile)
	route.Get("/storage/opengraph/{file}", ogFile)
	route.Get("/minipainting/login", func(r *web.Request) *web.Response { return web.Redirect("/manage/login") })
	route.Get("/minipainting/manage", func(r *web.Request) *web.Response { return web.Redirect("/manage/minipainting") })
	route.Get("/manage/login", login)
	route.Post("/manage/login", unlock).Middleware(middleware.ThrottlePerMinute(5))
	route.Post("/manage/logout", lock)
	admin := route.Prefix("/manage").Middleware(manageAuth{})
	admin.Get("/", dashboard)
	admin.Get("/minipainting", managePhotos)
	admin.Post("/minipainting/photos", storePhoto)
	admin.Put("/minipainting/photos/order", orderPhotos)
	admin.Patch("/minipainting/photos/{id}", updatePhoto)
	admin.Delete("/minipainting/photos/{id}", deletePhoto)
}

func baseURL(r *web.Request) string { return strings.TrimRight(config.From(r).App.URL, "/") }
func share(r *web.Request) (inertia.Props, error) {
	s := From(r).Content.Settings
	nav := []map[string]any{}
	for _, raw := range s["navigation"].([]any) {
		item := raw.(map[string]any)
		target := item["url"].(string)
		path := "/" + strings.Trim(target, "/")
		external := item["external"].(bool)
		active := r.URL.Path == path || path == "/" && strings.HasPrefix(r.URL.Path, "/posts/")
		if !external {
			target = baseURL(r) + path
		}
		nav = append(nav, map[string]any{"title": item["title"], "url": target, "external": external, "active": active && !external})
	}
	manage := r.URL.Path == "/manage" || strings.HasPrefix(r.URL.Path, "/manage/")
	canonical := baseURL(r) + r.URL.RequestURI()
	meta := head.Head{Canonical: head.CanonicalURL(canonical)}
	if manage {
		meta.Robots = "noindex, nofollow"
	}
	head.Merge(r, meta)
	return inertia.Props{"appName": "Dan Matthews", "navigation": nav, "socialLinks": s["social-links"], "canonical": canonical, "manage": manage}, nil
}
