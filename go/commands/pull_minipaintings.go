package commands

import (
	"context"
	"flag"
	"fmt"
	"strings"

	"app/photos"
	"go.laravel.com/console"
	"go.laravel.com/httpclient"
	"go.laravel.com/storage"
)

type PullMiniPaintings struct {
	from  string
	prune bool
}

func (*PullMiniPaintings) Name() string { return "minipainting:pull" }
func (*PullMiniPaintings) Description() string {
	return "Copy public gallery photos and captions from another site"
}
func (p *PullMiniPaintings) Flags(f *flag.FlagSet) {
	f.StringVar(&p.from, "from", "https://danmatthews.me", "Source site")
	f.BoolVar(&p.prune, "prune", false, "Delete photos only present locally")
}
func (p *PullMiniPaintings) Run(ctx context.Context, c *console.Console) error {
	remote, err := httpclient.GetJSON[struct {
		Photos []photos.Photo `json:"photos"`
	}](ctx, strings.TrimRight(p.from, "/")+"/minipainting.json")
	if err != nil {
		return err
	}
	files := map[string]bool{}
	for _, photo := range remote.Photos {
		if !photos.Path.MatchString(photo.File) {
			return fmt.Errorf("unexpected photo path %q", photo.File)
		}
		files[photo.File] = true
	}
	disk := storage.Use("public")
	for i, photo := range remote.Photos {
		exists, err := disk.Exists(ctx, photo.File)
		if err != nil {
			return err
		}
		if !exists {
			image, err := httpclient.EnsureSuccessful().Get(ctx, photo.URL)
			if err != nil {
				return err
			}
			if err = disk.Put(ctx, photo.File, image.Body); err != nil {
				return err
			}
		}
		remote.Photos[i].URL, remote.Photos[i].Src = "", ""
	}
	err = photos.Change(ctx, func(local []photos.Photo) ([]photos.Photo, error) {
		result := append([]photos.Photo{}, remote.Photos...)
		for _, photo := range local {
			if files[photo.File] {
				continue
			}
			if p.prune {
				if err := disk.Delete(ctx, photo.File); err != nil {
					return nil, err
				}
			} else {
				result = append(result, photo)
			}
		}
		return result, nil
	})
	if err == nil {
		c.Successf("Imported %d photos.", len(remote.Photos))
	}
	return err
}
