// Command demo renders the standalone GitHub Pages example. Run go generate at the module root.
package main

import (
	"bytes"
	_ "embed"
	"html/template"
	"log"
	"os"
	"path/filepath"

	palette "github.com/lukasschwab/go-palette"
)

//go:embed page.tmpl
var page string

type story struct{ Title, Source string }

type destination struct {
	File, Title, Description string
	Command                  palette.Command
	Stories                  []story
}

var destinations = []destination{
	{
		File: "index.html", Title: "Unread items", Description: "New stories from your feeds.",
		Command: palette.Command{Label: "Unread items", Keywords: "home inbox new"},
		Stories: []story{{"A note on the independent web", "Waxy.org"}, {"From the illustrated archive", "Public Domain Review"}},
	},
	{
		File: "all.html", Title: "All items", Description: "Read and unread stories from your feeds.",
		Command: palette.Command{Label: "All items", Keywords: "archive read"},
		Stories: []story{{"A note on the independent web", "Waxy.org"}, {"From the illustrated archive", "Public Domain Review"}, {"Inside a collection of paintings", "Musée d’Orsay"}},
	},
	{
		File: "feeds.html", Title: "Manage feeds", Description: "Browse your sample subscriptions.",
		Command: palette.Command{Label: "Manage feeds", Keywords: "subscriptions rss"},
	},
	{
		File: "waxy.html", Title: "Waxy.org", Description: "Sample feed · Web culture",
		Command: palette.Command{Label: "Open feed: Waxy.org", Keywords: "andy baio web"},
		Stories: []story{{"A note on the independent web", ""}, {"A few things worth bookmarking", ""}},
	},
	{
		File: "public-domain.html", Title: "Public Domain Review", Description: "Sample feed · History and illustrations",
		Command: palette.Command{Label: "Open feed: Public Domain Review", Keywords: "art history illustrations"},
		Stories: []story{{"From the illustrated archive", ""}, {"An early atlas of the night sky", ""}},
	},
	{
		File: "orsay.html", Title: "Musée d’Orsay", Description: "Sample feed · Museum and paintings",
		Command: palette.Command{Label: "Open feed: Musée d’Orsay", Keywords: "museum art painting"},
		Stories: []story{{"Inside a collection of paintings", ""}, {"A closer look at the impressionists", ""}},
	},
}

func main() {
	t := template.Must(template.New("demo").Parse(page))
	template.Must(palette.ParseInto(t))
	for _, current := range destinations {
		data := struct {
			destination
			Navigation, Feeds []destination
			Commands          []palette.Command
		}{destination: current, Navigation: destinations[:3], Feeds: destinations[3:]}
		for _, target := range destinations {
			if target.File != current.File {
				command := target.Command
				command.Href = target.File
				data.Commands = append(data.Commands, command)
			}
		}
		var out bytes.Buffer
		if err := t.Execute(&out, data); err != nil {
			log.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join("docs", current.File), out.Bytes(), 0o644); err != nil {
			log.Fatal(err)
		}
	}
}
