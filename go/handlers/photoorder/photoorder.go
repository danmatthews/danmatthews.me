package photoorder

import (
	"app/photos"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"
	"sort"
)

type Order struct {
	IDs []string `json:"ids"`
}

func (f *Order) Rules() validation.Rules { return validation.For(f, rule.Field(&f.IDs, rule.Required)) }

func Update(r *web.Request) *web.Response {
	form, err := r.Validate[Order]()
	if err != nil {
		return web.Fail(err)
	}
	positions := map[string]int{}
	for i, id := range form.IDs {
		positions[id] = i
	}
	position := func(id string) int {
		if i, ok := positions[id]; ok {
			return i
		}
		return len(form.IDs)
	}
	err = photos.Change(r, func(items []photos.Photo) ([]photos.Photo, error) {
		sort.SliceStable(items, func(i, j int) bool { return position(items[i].ID) < position(items[j].ID) })
		return items, nil
	})
	if err != nil {
		return web.Fail(err)
	}
	return web.Back()
}
