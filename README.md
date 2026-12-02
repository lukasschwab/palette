# Go Palette

A minimal Cmd/Ctrl+K menu for Go `html/template` apps. One subtemplate renders a native `<dialog>`, plain browser controls, and inline CSS and JavaScript. No static asset route, framework, or runtime dependency. Requires Go 1.22+.

## Use it

With GitHub credentials available to Git, install the private module:

```sh
GOPRIVATE=github.com/lukasschwab/go-palette go get github.com/lukasschwab/go-palette@v0.1.0
```

Add the named template to the same set as your page, before executing it:

```go
import palette "github.com/lukasschwab/go-palette"

// In template setup (tmpl is your *html/template.Template):
template.Must(palette.ParseInto(tmpl))

// Set this field on your page data:
commands := []palette.Command{
    {Label: "Unread items", Href: "/items", Keywords: "inbox new"},
    {Label: "Manage feeds", Href: "/feeds", Keywords: "rss subscriptions"},
}
```

```gotemplate
{{template "palette" .PaletteCommands}}
```

Render once in the page body, outside forms and htmx swap targets. Commands are links; build the list from data your page already has (e.g. Reader's feeds). Search runs locally; there are no mutation actions or async providers. Keep ordinary navigation available without JS. This release requires a Content Security Policy that permits its inline script and style.

## Style it (optional)

Use ordinary app CSS. The component's selectors have zero specificity, so overrides do not depend on stylesheet order:

```css
[data-go-palette] { border: 1px solid currentColor; }
[data-go-palette]::backdrop { background: rgb(0 0 0 / 20%); }
```

## Demo

Open `docs/index.html` directly. Run `go generate ./...` to rebuild it from the Go package and `go test ./...` to test the template. The demo has six separate Reader-style HTML pages and an optional app CSS override. Open the palette, search for `musee`, and press Enter to visit the feed page; then use the palette there to return to Unread items. All links are relative, so the demo also works under a GitHub Pages project path.

To publish later, choose **Settings → Pages → Deploy from a branch → `main` → `/docs`**, if your GitHub plan supports Pages for private repositories. Pages can be public even when the source repo is private. Publishing is not enabled.
