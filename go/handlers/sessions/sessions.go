package sessions

import (
	"errors"
	"go.laravel.com/auth"
	"go.laravel.com/head"
	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"
)

type Login struct {
	Password string `json:"password"`
}

func (f *Login) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Password, rule.Required))
}

func Create(r *web.Request) *web.Response {
	head.Merge(r, head.Head{Title: "Manage"})
	return inertia.Render("Manage/Login")
}
func Store(r *web.Request) *web.Response {
	form, err := r.Validate[Login]()
	if err != nil {
		return web.Fail(err)
	}
	if err = auth.Attempt(r, "dan@danmatthews.me", form.Password, true); err != nil {
		var invalid *web.InputError
		if errors.As(err, &invalid) {
			return web.Back().WithError("password", "That password isn't right.")
		}
		return web.Fail(err)
	}
	return auth.RedirectIntendedRoute("dashboard")
}
func Destroy(r *web.Request) *web.Response {
	if err := auth.Logout(r); err != nil {
		return web.Fail(err)
	}
	inertia.ClearHistory(r)
	return web.RedirectRoute("login")
}
