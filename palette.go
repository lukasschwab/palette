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

//go:generate go run ./cmd/demo

//go:embed palette.tmpl
var markup string

// ParseInto adds the "palette" template, which takes a []Command, to t's
// template set. Call it at startup, before executing any template in the set.
func ParseInto(t *template.Template) (*template.Template, error) {
	return t.Parse(markup)
}
