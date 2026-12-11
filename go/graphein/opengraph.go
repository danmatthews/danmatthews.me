package graphein

import (
	"app/resources"
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"go.laravel.com/config"
	"go.laravel.com/process"
	"go.laravel.com/storage"
	"html/template"
	"os"
	"path/filepath"
	"strings"
	"time"
)

func RenderOG(ctx context.Context, e Entry) (string, error) {
	cfg := config.From(ctx)
	logo, err := os.ReadFile(filepath.Join(cfg.App.BasePath, "public/icons/favicon.svg"))
	if err != nil {
		return "", err
	}
	font, err := os.ReadFile(filepath.Join(cfg.App.BasePath, "resources/fonts/dmsans.ttf"))
	if err != nil {
		return "", err
	}
	tpl, err := template.ParseFS(resources.Views, "og.html")
	if err != nil {
		return "", err
	}
	data := map[string]any{"Title": e.Title, "Excerpt": e.Excerpt, "URL": strings.TrimRight(cfg.App.URL, "/") + e.Path(), "Logo": template.URL("data:image/svg+xml;base64," + base64.StdEncoding.EncodeToString(logo)), "Font": template.URL("data:font/ttf;base64," + base64.StdEncoding.EncodeToString(font))}
	var out bytes.Buffer
	err = tpl.Execute(&out, data)
	return out.String(), err
}

func GenerateOG(ctx context.Context, c *Catalog) error {
	jobs := []map[string]string{}
	for _, e := range c.Entries {
		if e.Type != "post" {
			continue
		}
		html, err := RenderOG(ctx, e)
		if err != nil {
			return err
		}
		jobs = append(jobs, map[string]string{"html": html, "id": e.ID})
	}
	data, err := json.Marshal(jobs)
	if err != nil {
		return err
	}
	result, err := process.Input(string(data)).Timeout(2*time.Minute).EnsureSuccessful().Run(ctx, "node", "resources/scripts/opengraph.mjs")
	if err != nil {
		return err
	}
	var images []struct {
		ID  string `json:"id"`
		PNG []byte `json:"png"`
	}
	if err = json.Unmarshal([]byte(result.Output), &images); err != nil {
		return err
	}
	for _, img := range images {
		if err = storage.Use("public").Put(ctx, "opengraph/"+img.ID+".png", img.PNG); err != nil {
			return err
		}
	}
	return nil
}
