package graphein

import (
	"bytes"
	"crypto/md5"
	"encoding/json"
	"fmt"
	"html"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"

	"github.com/gosimple/slug"
	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/extension"
	"github.com/yuin/goldmark/renderer"
	gmhtml "github.com/yuin/goldmark/renderer/html"
	"github.com/yuin/goldmark/text"
	"github.com/yuin/goldmark/util"
	"gopkg.in/yaml.v3"
)

type Entry struct {
	ID          string    `yaml:"id" json:"id"`
	Title       string    `yaml:"title" json:"title"`
	Slug        string    `yaml:"slug" json:"slug"`
	Excerpt     string    `yaml:"excerpt" json:"excerpt"`
	Date        string    `yaml:"date" json:"date"`
	Topics      []string  `yaml:"topics" json:"topics"`
	Updated     any       `yaml:"updated" json:"updated"`
	LocalOnly   bool      `yaml:"local_only" json:"local_only"`
	URL         string    `json:"url"`
	Description string    `json:"description"`
	Type        string    `json:"type"`
	Content     string    `json:"content"`
	Published   time.Time `yaml:"-" json:"-"`
}

type Catalog struct {
	Entries             []Entry
	Settings            map[string]any
	About, Gallery, Bio string
}

var identifier = regexp.MustCompile(`^[a-zA-Z0-9]+$`)
var tags = regexp.MustCompile(`<[^>]*>`)

func LoadContent(root, environment string) (*Catalog, error) {
	c := &Catalog{}
	b, err := os.ReadFile(filepath.Join(root, "content/site.json"))
	if err != nil {
		return nil, err
	}
	if err = json.Unmarshal(b, &c.Settings); err != nil {
		return nil, err
	}
	files, err := filepath.Glob(filepath.Join(root, "content/posts/*.md"))
	if err != nil {
		return nil, err
	}
	sources := make([][]byte, 0, len(files))
	for _, file := range files {
		data, err := os.ReadFile(file)
		if err != nil {
			return nil, err
		}
		data = bytes.ReplaceAll(data, []byte("\r\n"), []byte("\n"))
		parts := bytes.SplitN(data, []byte("---\n"), 3)
		if len(parts) != 3 || len(parts[0]) != 0 {
			return nil, fmt.Errorf("%s: missing front matter", file)
		}
		var e Entry
		if err := yaml.Unmarshal(parts[1], &e); err != nil {
			return nil, fmt.Errorf("%s: %w", file, err)
		}
		if e.LocalOnly && environment != "local" {
			continue
		}
		if !identifier.MatchString(e.ID) || e.Title == "" || e.Slug == "" {
			return nil, fmt.Errorf("%s: invalid post metadata", file)
		}
		for _, previous := range c.Entries {
			if previous.ID == e.ID {
				return nil, fmt.Errorf("duplicate post ID %s", e.ID)
			}
		}
		e.Type = "post"
		c.Entries = append(c.Entries, e)
		sources = append(sources, parts[2])
	}
	md := goldmark.New(goldmark.WithExtensions(extension.GFM), goldmark.WithRendererOptions(gmhtml.WithUnsafe()))
	blocks := []codeBlock{}
	for _, source := range sources {
		doc := md.Parser().Parse(text.NewReader(source))
		_ = ast.Walk(doc, func(n ast.Node, entering bool) (ast.WalkStatus, error) {
			if code, ok := n.(*ast.FencedCodeBlock); ok && entering {
				blocks = append(blocks, block(code, source))
			}
			return ast.WalkContinue, nil
		})
	}
	rendered := []string{}
	if len(blocks) > 0 {
		input, _ := json.Marshal(blocks)
		cmd := exec.Command("node", filepath.Join(root, "resources/scripts/highlight.mjs"))
		cmd.Dir, cmd.Stdin = root, bytes.NewReader(input)
		var stderr bytes.Buffer
		cmd.Stderr = &stderr
		output, err := cmd.Output()
		if err != nil {
			return nil, fmt.Errorf("syntax highlighting: %w: %s", err, stderr.String())
		}
		if err = json.Unmarshal(output, &rendered); err != nil {
			return nil, err
		}
		if len(rendered) != len(blocks) {
			return nil, fmt.Errorf("syntax highlighter returned an incomplete result")
		}
	}
	highlighted := map[codeBlock]string{}
	for i, b := range blocks {
		highlighted[b] = rendered[i]
	}
	md.Renderer().AddOptions(renderer.WithNodeRenderers(util.Prioritized(&codeRenderer{highlighted}, 100)))
	for i, source := range sources {
		var out bytes.Buffer
		if err := md.Convert(source, &out); err != nil {
			return nil, err
		}
		c.Entries[i].Content = out.String()
	}
	b, err = os.ReadFile(filepath.Join(root, "content/links.json"))
	if err != nil {
		return nil, err
	}
	var links []Entry
	if err = json.Unmarshal(b, &links); err != nil {
		return nil, err
	}
	for _, e := range links {
		e.ID, e.Type, e.Excerpt = fmt.Sprintf("%x", md5.Sum([]byte(e.URL))), "link", e.Description
		c.Entries = append(c.Entries, e)
	}
	for i := range c.Entries {
		e := &c.Entries[i]
		e.Published, err = time.Parse("2006-01-02 15:04:05", e.Date)
		if err != nil {
			return nil, fmt.Errorf("%s: invalid date: %w", e.Title, err)
		}
	}
	sort.SliceStable(c.Entries, func(i, j int) bool { return c.Entries[i].Published.After(c.Entries[j].Published) })
	for name, dst := range map[string]*string{"about": &c.About, "gallery": &c.Gallery} {
		b, err := os.ReadFile(filepath.Join(root, "content", name+".md"))
		if err != nil {
			return nil, err
		}
		*dst, err = markdown(string(b))
		if err != nil {
			return nil, err
		}
	}
	c.Bio, err = markdown(c.Settings["home"].(map[string]any)["bio"].(string))
	if err != nil {
		return nil, err
	}
	openSource := c.Settings["work"].(map[string]any)["open_source"].(map[string]any)
	openSource["description"], err = markdown(openSource["description"].(string))
	return c, err
}

func markdown(source string) (string, error) {
	var out bytes.Buffer
	err := goldmark.New(goldmark.WithExtensions(extension.GFM), goldmark.WithRendererOptions(gmhtml.WithUnsafe())).Convert([]byte(source), &out)
	return out.String(), err
}

type codeBlock struct {
	Code string `json:"code"`
	Lang string `json:"lang"`
}

func block(n *ast.FencedCodeBlock, source []byte) codeBlock {
	var b strings.Builder
	for i := 0; i < n.Lines().Len(); i++ {
		segment := n.Lines().At(i)
		b.Write(segment.Value(source))
	}
	return codeBlock{b.String(), string(n.Language(source))}
}

type codeRenderer struct{ rendered map[codeBlock]string }

func (c *codeRenderer) RegisterFuncs(reg renderer.NodeRendererFuncRegisterer) {
	reg.Register(ast.KindFencedCodeBlock, func(w util.BufWriter, source []byte, n ast.Node, entering bool) (ast.WalkStatus, error) {
		if entering {
			_, err := w.WriteString(c.rendered[block(n.(*ast.FencedCodeBlock), source)])
			return ast.WalkSkipChildren, err
		}
		return ast.WalkContinue, nil
	})
}

func (e Entry) Path() string { return "/posts/" + e.Slug + "-" + e.ID }
func (e Entry) TopicProps(base string) []map[string]string {
	topics := []map[string]string{}
	for _, topic := range e.Topics {
		if name := strings.TrimSpace(topic); name != "" {
			s := slug.Make(name)
			topics = append(topics, map[string]string{"name": name, "slug": s, "url": base + "/topics/" + s})
		}
	}
	return topics
}
func (e Entry) Props(base string) map[string]any {
	target := base + e.Path()
	domain := ""
	if e.Type == "link" {
		target = e.URL
		u, _ := url.Parse(e.URL)
		if u != nil {
			domain = strings.TrimPrefix(u.Hostname(), "www.")
		}
	}
	return map[string]any{"id": e.ID, "title": e.Title, "slug": e.Slug, "excerpt": e.Excerpt, "type": e.Type, "url": target, "root_domain": domain, "topics": e.TopicProps(base), "date": map[string]string{"iso": e.Published.Format(time.RFC3339), "formatted": ordinal(e.Published.Day()) + e.Published.Format(" January 2006"), "short": ordinal(e.Published.Day()) + e.Published.Format(" Jan, 2006")}}
}
func ordinal(day int) string {
	suffix := "th"
	if day < 11 || day > 13 {
		switch day % 10 {
		case 1:
			suffix = "st"
		case 2:
			suffix = "nd"
		case 3:
			suffix = "rd"
		}
	}
	return fmt.Sprintf("%d%s", day, suffix)
}
func ReadingTime(content string) int {
	return max(1, (len(strings.Fields(html.UnescapeString(tags.ReplaceAllString(content, " "))))+199)/200)
}
