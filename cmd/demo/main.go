// Command demo renders the standalone GitHub Pages example. Run go generate at the module root.
package main

import (
	"bytes"
	_ "embed"
	"encoding/json"
	"flag"
	"html/template"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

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
	listen := flag.String("listen", "", "serve the live-search example at this address instead of generating static files")
	flag.Parse()
	t := template.Must(template.New("demo").Parse(page))
	template.Must(palette.ParseInto(t))
	if *listen != "" {
		server := &http.Server{Addr: *listen, Handler: liveDemo(t), ReadHeaderTimeout: 5 * time.Second}
		log.Fatal(server.ListenAndServe())
	}
	for _, current := range destinations {
		out, err := render(t, current, "")
		if err != nil {
			log.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join("docs", current.File), out, 0o644); err != nil {
			log.Fatal(err)
		}
	}
}

func render(t *template.Template, current destination, searchURL string) ([]byte, error) {
	data := struct {
		destination
		Navigation, Feeds []destination
		Palette           palette.Options
	}{destination: current, Navigation: destinations[:3], Feeds: destinations[3:], Palette: palette.Options{SearchURL: searchURL}}
	for _, target := range destinations {
		if target.File != current.File {
			command := target.Command
			command.Href = target.File
			data.Palette.Commands = append(data.Palette.Commands, command)
		}
	}
	var out bytes.Buffer
	err := t.Execute(&out, data)
	return out.Bytes(), err
}

func liveDemo(t *template.Template) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /search", search)
	for _, current := range destinations {
		serve := func(w http.ResponseWriter, r *http.Request) {
			out, err := render(t, current, "search")
			if err != nil {
				log.Print(err)
				http.Error(w, "Could not render the page", http.StatusInternalServerError)
				return
			}
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			w.Write(out)
		}
		mux.HandleFunc("GET /"+current.File, serve)
		if current.File == "index.html" {
			mux.HandleFunc("GET /{$}", serve)
		}
	}
	return mux
}

func search(w http.ResponseWriter, r *http.Request) {
	q := strings.TrimSpace(strings.ToLower(r.URL.Query().Get("q")))
	results := []palette.Result{}
	if len([]rune(q)) >= 2 {
		// Index the sample feed pages, not the aggregate views that repeat their stories.
		for _, feed := range destinations[3:] {
			for _, story := range feed.Stories {
				if strings.Contains(strings.ToLower(story.Title), q) {
					results = append(results, palette.Result{Label: story.Title + " — " + feed.Title, Href: feed.File})
				}
			}
		}
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(results)
}
