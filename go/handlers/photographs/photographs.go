package photographs

import (
	"app/photos"
	"crypto/rand"
	"go.laravel.com/date"
	"go.laravel.com/head"
	"go.laravel.com/inertia"
	"go.laravel.com/storage"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"
	_ "golang.org/x/image/webp"
	"image"
	_ "image/jpeg"
	_ "image/png"
	"path/filepath"
	"strings"
)

type Details struct {
	Caption string  `json:"caption"`
	Date    *string `json:"date"`
}

func (f *Details) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Caption, rule.Max(500)), rule.Field(&f.Date, rule.DateFormat("2006-01-02")))
}

type Upload struct {
	Image   *web.Upload `json:"image"`
	Caption string      `json:"caption"`
	Date    *string     `json:"date"`
}

func (f *Upload) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Image, rule.Required, rule.Image, rule.Mimes("jpeg", "png", "webp"), rule.Max(10240)), rule.Field(&f.Caption, rule.Max(500)), rule.Field(&f.Date, rule.DateFormat("2006-01-02")))
}

func Index(r *web.Request) *web.Response {
	head.Merge(r, head.Head{Title: "Miniature painting"})
	items, err := photos.WithURLs(r)
	if err != nil {
		return web.Fail(err)
	}
	return inertia.Render("Manage/MiniPainting", inertia.Props{"photos": items})
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[Upload]()
	if err != nil {
		return web.Fail(err)
	}
	file, err := form.Image.Open()
	if err != nil {
		return web.Fail(err)
	}
	defer file.Close()
	size, _, err := image.DecodeConfig(file)
	if err != nil {
		return web.Fail(err)
	}
	// Keep filenames compatible with the PHP gallery importer.
	name := strings.ToLower(rand.Text()) + "." + form.Image.Extension()
	path, err := form.Image.StoreAs(r, storage.Use("public"), "minipainting", name)
	if err != nil {
		return web.Fail(err)
	}
	if form.Date == nil {
		d := date.Now(r).Format("2006-01-02")
		form.Date = &d
	}
	p := photos.Photo{ID: strings.TrimSuffix(filepath.Base(path), filepath.Ext(path)), File: path, Width: size.Width, Height: size.Height, Caption: form.Caption, Date: form.Date}
	if err = photos.Change(r, func(items []photos.Photo) ([]photos.Photo, error) { return photos.Insert(items, p), nil }); err != nil {
		_ = storage.Use("public").Delete(r, path)
		return web.Fail(err)
	}
	return web.Back()
}

func Update(r *web.Request) *web.Response {
	form, err := r.Validate[Details]()
	if err != nil {
		return web.Fail(err)
	}
	err = photos.Change(r, func(items []photos.Photo) ([]photos.Photo, error) {
		for i, p := range items {
			if p.ID != r.PathValue("id") {
				continue
			}
			old := photos.Date(p)
			p.Caption, p.Date = form.Caption, form.Date
			if old == photos.Date(p) {
				items[i] = p
				return items, nil
			}
			return photos.Insert(append(items[:i], items[i+1:]...), p), nil
		}
		return items, nil
	})
	if err != nil {
		return web.Fail(err)
	}
	return web.Back()
}

func Destroy(r *web.Request) *web.Response {
	var removed string
	err := photos.Change(r, func(items []photos.Photo) ([]photos.Photo, error) {
		for i, p := range items {
			if p.ID == r.PathValue("id") {
				removed = p.File
				return append(items[:i], items[i+1:]...), nil
			}
		}
		return items, nil
	})
	if err != nil {
		return web.Fail(err)
	}
	if removed != "" {
		if err = storage.Use("public").Delete(r, removed); err != nil {
			return web.Fail(err)
		}
	}
	return web.Back()
}
