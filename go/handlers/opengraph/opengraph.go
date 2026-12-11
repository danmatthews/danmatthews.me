package opengraph

import (
	"app/graphein"
	"app/handlers/posts"
	"go.laravel.com/web"
)

func Show(r *web.Request) *web.Response {
	e, failure := posts.Resolve(r)
	if failure != nil {
		return failure
	}
	html, err := graphein.RenderOG(r, *e)
	if err != nil {
		return web.Fail(err)
	}
	return web.HTML(html)
}
