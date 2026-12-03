// Command demo generates the standalone static example. Run go generate at the module root.
package main

import (
	_ "embed"
	"html/template"
	"log"
	"os"

	"github.com/lukasschwab/palette"
)

//go:embed page.tmpl
var page string

func init() {
	if err := os.MkdirAll("demo/generated", 0o755); err != nil {
		log.Fatal(err)
	}
}

func main() {
	// Parse the base page template. page.tmpl references palette:
	//
	// 	{{template "palette" .Palette}}
	t := template.Must(template.New("demo").Parse(page))

	// Add the palette subtemplate definition to t.
	template.Must(t.Parse(palette.Template))

	data := struct {
		Title   string
		Palette palette.Options
	}{
		Title: "Go Command Palette",
		Palette: palette.Options{Commands: []palette.Command{
			{Label: "Introduction", Href: "#introduction", Keywords: "start"},
			{Label: "Praesent", Href: "#praesent"},
			{Label: "Vivamus", Href: "#vivamus"},
			{Label: "Curabitur", Href: "#curabitur"},
		}},
	}

	if out, err := os.Create("demo/generated/index.html"); err != nil {
		log.Fatal(err)
	} else if err := t.Execute(out, data); err != nil {
		out.Close()
		log.Fatal(err)
	} else if err := out.Close(); err != nil {
		log.Fatal(err)
	}
}
