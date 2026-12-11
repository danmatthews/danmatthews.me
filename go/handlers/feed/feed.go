package feed

import (
	"app/services"
	"encoding/xml"
	"go.laravel.com/config"
	"go.laravel.com/date"
	"go.laravel.com/web"
	"strings"
	"time"
)

func Show(r *web.Request) *web.Response {
	base := strings.TrimRight(config.From(r).App.URL, "/")
	f := atomFeed{ID: base + "/feed", Title: "Dan Matthews", Link: atomLink{base + "/feed", "self"}, Updated: date.Now(r).UTC().Format(time.RFC3339)}
	for _, e := range services.From(r).Content.Entries {
		id, target, category, summary := e.ID, base+e.Path(), "Post", e.Excerpt
		if e.Type == "link" {
			id, target, category = e.URL, e.URL, "Link"
			if summary == "" {
				summary = "A link to " + e.Props(base)["root_domain"].(string) + "."
			}
		}
		f.Entries = append(f.Entries, atomEntry{id, e.Title, e.Published.Format(time.RFC3339), atomLink{target, "alternate"}, atomText{"html", summary}, atomAuthor{"Dan Matthews", "dan@danmatthews.me"}, atomCategory{category}})
	}
	if len(f.Entries) > 0 {
		f.Updated = f.Entries[0].Updated
	}
	b, err := xml.MarshalIndent(f, "", "  ")
	if err != nil {
		return web.Fail(err)
	}
	return web.Text(xml.Header+string(b)).WithHeader("Content-Type", "application/atom+xml; charset=utf-8")
}

type atomLink struct {
	Href string `xml:"href,attr"`
	Rel  string `xml:"rel,attr,omitempty"`
}
type atomText struct {
	Type  string `xml:"type,attr"`
	Value string `xml:",chardata"`
}
type atomAuthor struct {
	Name  string `xml:"name"`
	Email string `xml:"email"`
}
type atomCategory struct {
	Term string `xml:"term,attr"`
}
type atomEntry struct {
	ID       string       `xml:"id"`
	Title    string       `xml:"title"`
	Updated  string       `xml:"updated"`
	Link     atomLink     `xml:"link"`
	Summary  atomText     `xml:"summary"`
	Author   atomAuthor   `xml:"author"`
	Category atomCategory `xml:"category"`
}
type atomFeed struct {
	XMLName xml.Name    `xml:"http://www.w3.org/2005/Atom feed"`
	ID      string      `xml:"id"`
	Title   string      `xml:"title"`
	Updated string      `xml:"updated"`
	Link    atomLink    `xml:"link"`
	Entries []atomEntry `xml:"entry"`
}
