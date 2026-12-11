package photos

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"regexp"
	"time"

	"go.laravel.com/cache"
	"go.laravel.com/storage"
)

type Photo struct {
	ID      string  `json:"id"`
	File    string  `json:"file"`
	Width   int     `json:"width"`
	Height  int     `json:"height"`
	Caption string  `json:"caption"`
	Date    *string `json:"date"`
	Src     string  `json:"src,omitempty"`
	URL     string  `json:"url,omitempty"`
}

var Path = regexp.MustCompile(`^minipainting/[a-z0-9]+\.(jpe?g|png|webp)$`)

func All(ctx context.Context) ([]Photo, error) {
	result := []Photo{}
	data, err := storage.Get(ctx, "minipainting.json")
	if errors.Is(err, fs.ErrNotExist) {
		return result, nil
	}
	if err != nil {
		return nil, err
	}
	if err = json.Unmarshal(data, &result); err != nil {
		return nil, err
	}
	for _, p := range result {
		if !Path.MatchString(p.File) {
			return nil, fmt.Errorf("unsafe photo path %q", p.File)
		}
	}
	if result == nil {
		result = []Photo{}
	}
	return result, nil
}

func WithURLs(ctx context.Context) ([]Photo, error) {
	result, err := All(ctx)
	if err != nil {
		return nil, err
	}
	for i := range result {
		result[i].Src, err = storage.Use("public").URL(ctx, result[i].File)
		if err != nil {
			return nil, err
		}
	}
	return result, nil
}

func Change(ctx context.Context, change func([]Photo) ([]Photo, error)) error {
	return cache.Lock("minipainting-manifest", 30*time.Second).BlockRun(ctx, 10*time.Second, func(ctx context.Context) error {
		items, err := All(ctx)
		if err != nil {
			return err
		}
		items, err = change(items)
		if err != nil {
			return err
		}
		if items == nil {
			items = []Photo{}
		}
		data, err := json.MarshalIndent(items, "", "    ")
		if err != nil {
			return err
		}
		return storage.Put(ctx, "minipainting.json", data)
	})
}

func Date(p Photo) string {
	if p.Date == nil {
		return ""
	}
	return *p.Date
}

func Insert(items []Photo, p Photo) []Photo {
	at := 0
	for i, other := range items {
		if Date(other) > Date(p) {
			at = i + 1
		}
	}
	items = append(items, Photo{})
	copy(items[at+1:], items[at:])
	items[at] = p
	return items
}
