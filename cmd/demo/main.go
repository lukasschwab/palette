// Command demo renders the standalone GitHub Pages example. Run go generate at the module root.
package main

import (
	"bytes"
	_ "embed"
	"html/template"
	"log"
	"os"

	palette "github.com/lukasschwab/go-palette"
)

//go:embed page.tmpl
var page string

func main() {
	t := template.Must(template.New("demo").Parse(page))
	template.Must(palette.ParseInto(t))
	commands := []palette.Command{
		{Label: "Unread items", Href: "#unread", Keywords: "inbox new"},
		{Label: "All items", Href: "#all", Keywords: "archive read"},
		{Label: "Manage feeds", Href: "#feeds", Keywords: "subscriptions rss"},
		{Label: "Open feed: Waxy.org", Href: "#waxy", Keywords: "andy baio web"},
		{Label: "Open feed: Public Domain Review", Href: "#public-domain", Keywords: "art history illustrations"},
		{Label: "Open feed: Musée d’Orsay", Href: "#orsay", Keywords: "museum art painting"},
	}
	var out bytes.Buffer
	if err := t.Execute(&out, commands); err != nil {
		log.Fatal(err)
	}
	if err := os.WriteFile("docs/index.html", out.Bytes(), 0o644); err != nil {
		log.Fatal(err)
	}
}
