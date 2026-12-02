// Package palette provides a command palette for Go HTML templates.
package palette

import (
	_ "embed"
	"html/template"
)

// Command describes a navigation link. Keywords are optional search aliases.
// Href may be a relative URL, an absolute HTTP(S) URL, or a fragment.
type Command struct {
	Label    string
	Href     string
	Keywords string
}

// Options configures the "palette/search" template. An empty SearchURL
// disables remote search. A nonempty URL must point to a same-origin endpoint
// that accepts a GET with a q parameter and returns a JSON array of Results.
type Options struct {
	Commands  []Command
	SearchURL string
}

// Result is a remote search result. Href must resolve to a same-origin HTTP(S)
// URL relative to the page containing the palette.
type Result struct {
	Label string `json:"label"`
	Href  string `json:"href"`
}

//go:generate go run ./cmd/demo

//go:embed palette.tmpl
var markup string

// ParseInto adds "palette" (taking []Command) and "palette/search" (taking
// Options) to t's template set. Call it before executing any template in the set.
func ParseInto(t *template.Template) (*template.Template, error) {
	return t.Funcs(template.FuncMap{
		"goPaletteLocal": func(commands []Command) Options { return Options{Commands: commands} },
	}).Parse(markup)
}
