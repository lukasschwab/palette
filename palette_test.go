package palette_test

import (
	"html/template"
	"strings"
	"testing"

	"github.com/lukasschwab/palette"
)

func TestPaletteTemplate(t *testing.T) {
	page := template.Must(template.New("page").Parse(`<main>{{template "palette" .Palette}}</main>`))
	template.Must(page.Parse(palette.Template))
	data := struct{ Palette palette.Options }{Palette: palette.Options{Commands: []palette.Command{
		{Label: `<b>Waxy & Co.</b>`, Href: `/items?feed=7&show_all=true`, Keywords: `rss "web"`},
		{Label: "Blocked URL", Href: "javascript:void(0)"},
	}}}
	var out strings.Builder
	if err := page.Execute(&out, data); err != nil {
		t.Fatal(err)
	}
	html := out.String()
	if strings.Contains(html, `data-search-url=`) {
		t.Error("local template unexpectedly configured a search endpoint")
	}
	if strings.Count(html, "<button") != 1 || !strings.Contains(html, `<button type="button">Close</button>`) {
		t.Error("the dialog's Close button should be the only rendered button")
	}
	for _, want := range []string{
		`<main>`, `<dialog id="go-palette"`, `<style>`, `<script>`, `dialog.showModal()`,
		`href="/items?feed=7&amp;show_all=true"`, `data-keywords="rss &#34;web&#34;"`,
		`&lt;b&gt;Waxy &amp; Co.&lt;/b&gt;`, `href="#ZgotmplZ"`,
	} {
		if !strings.Contains(html, want) {
			t.Errorf("rendered page missing %q", want)
		}
	}
}

func TestPaletteTemplateWithSearch(t *testing.T) {
	page := template.Must(template.New("page").Parse(`{{template "palette" .}}`))
	template.Must(page.Parse(palette.Template))
	var out strings.Builder
	err := page.Execute(&out, palette.Options{
		Commands:  []palette.Command{{Label: "Unread", Href: "/items"}},
		SearchURL: `/search?type=article&order=new`,
	})
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{`data-search-url="/search?type=article&amp;order=new"`, `href="/items"`} {
		if !strings.Contains(out.String(), want) {
			t.Errorf("rendered page missing %q", want)
		}
	}
}
