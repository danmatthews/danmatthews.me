package site

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"html/template"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"go.laravel.com/config"
	"go.laravel.com/web"
)

func renderOG(root, base string, e Entry) (string, error) {
	logo, err := os.ReadFile(filepath.Join(root, "public/icons/favicon.svg"))
	if err != nil {
		return "", err
	}
	font, err := os.ReadFile(filepath.Join(root, "resources/fonts/dmsans.ttf"))
	if err != nil {
		return "", err
	}
	tpl, err := template.ParseFS(views, "views/og.html")
	if err != nil {
		return "", err
	}
	data := map[string]any{"Title": e.Title, "Excerpt": e.Excerpt, "URL": strings.TrimRight(base, "/") + e.Path(), "Logo": template.URL("data:image/svg+xml;base64," + base64.StdEncoding.EncodeToString(logo)), "Font": template.URL("data:font/ttf;base64," + base64.StdEncoding.EncodeToString(font))}
	var out bytes.Buffer
	err = tpl.Execute(&out, data)
	return out.String(), err
}
func ogPage(r *web.Request) *web.Response {
	e, failure := resolvePost(r)
	if failure != nil {
		return failure
	}
	html, err := renderOG(config.From(r).App.BasePath, baseURL(r), *e)
	if err != nil {
		return web.Fail(err)
	}
	return web.HTML(html)
}
func ogFile(r *web.Request) *web.Response {
	name := r.PathValue("file")
	id, ok := strings.CutSuffix(name, ".png")
	if !ok || !identifier.MatchString(id) {
		return web.Abort(404)
	}
	// A local-only post's old image must not leak after switching to production.
	for _, e := range From(r).Content.Entries {
		if e.Type == "post" && e.ID == id {
			return web.File(filepath.Join(From(r).Photos.Root, "public/opengraph", name))
		}
	}
	return web.Abort(404)
}
func generateOG(ctx context.Context, c *Catalog, root, storage, base string) error {
	jobs := []map[string]string{}
	dir := filepath.Join(storage, "public/opengraph")
	if err := os.MkdirAll(dir, 0755); err != nil {
		return err
	}
	for _, e := range c.Entries {
		if e.Type == "post" {
			html, err := renderOG(root, base, e)
			if err != nil {
				return err
			}
			jobs = append(jobs, map[string]string{"html": html, "path": filepath.Join(dir, e.ID+".png")})
		}
	}
	data, err := json.Marshal(jobs)
	if err != nil {
		return err
	}
	cmd := exec.CommandContext(ctx, "node", filepath.Join(root, "resources/go/opengraph.mjs"))
	cmd.Stdin = bytes.NewReader(data)
	output, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("Open Graph generation: %w: %s", err, output)
	}
	return nil
}
