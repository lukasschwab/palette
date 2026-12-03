# Go Palette

A minimal Cmd/Ctrl+K menu for Go `html/template` apps. One subtemplate renders a native `<dialog>`, plain browser controls, and inline CSS and JavaScript. No static asset route, framework, or runtime dependency. Requires Go 1.22+.

## Use it

With GitHub credentials available to Git, install the private module:

```sh
GOPRIVATE=github.com/lukasschwab/go-palette go get github.com/lukasschwab/go-palette@v0.3.0
```

Add the named template to the same set as your page, before executing it:

```go
import palette "github.com/lukasschwab/go-palette"

// In template setup (tmpl is your *html/template.Template):
template.Must(palette.ParseInto(tmpl))

// Pass options as Palette on your page data:
options := palette.Options{
    Commands: []palette.Command{
        {Label: "Unread items", Href: "/items", Keywords: "inbox new"},
        {Label: "Manage feeds", Href: "/feeds", Keywords: "rss subscriptions"},
    },
}
```

```gotemplate
{{template "palette" .Palette}}
```

Render once in the page body, outside forms and htmx swap targets. Commands are links; build the list from data your page already has (e.g. Reader's feeds). By default, search runs entirely locally. Keep ordinary navigation available without JS. The palette requires a Content Security Policy that permits its inline script and style.

Upgrading from v0.2: wrap any `[]palette.Command` template argument in `palette.Options{Commands: commands}`. If you already pass `Options` to `palette/search`, rename the template call to `palette`.

## Live search (optional)

Set `SearchURL` on the same options struct (e.g. `options.SearchURL = "/palette/search"`). The template call stays the same. An empty `SearchURL` disables live search.

The same-origin endpoint receives `GET /palette/search?q=monet`. Return a JSON array of `palette.Result` values in display order, or `[]` for no matches:

```json
[{"label":"Claude Monet","href":"/artists/42"}]
```

Keep authorization and ranking in your app. Results are plain text and must link to same-origin HTTP(S) URLs. Relative endpoint and result URLs resolve against the page, not the search endpoint. The palette filters local commands immediately, then adds up to ten remote matches after a 250 ms debounce for queries of two or more characters. It cancels outdated requests and leaves local commands usable if the endpoint fails.

## Style it (optional)

Use ordinary app CSS. The palette wraps its default selectors in `:where()` so they match normally but have zero specificity. A selector like `[data-go-palette]` beats a matching default even if the app rule comes first (assuming the same cascade layer and importance):

```css
[data-go-palette] { border: 1px solid currentColor; }
[data-go-palette]::backdrop { background: rgb(0 0 0 / 20%); }
```

## Demo

Open `docs/index.html` directly. Run `go generate ./...` to rebuild it from the Go package and `go test ./...` to test the template. The demo has six separate Reader-style HTML pages and an optional app CSS override. Open the palette, search for `musee`, and press Enter to visit the feed page; then use the palette there to return to Unread items. All links are relative, so the demo also works under a GitHub Pages project path.

To try live search, run `go run ./cmd/demo -listen 127.0.0.1:8044`, open the demo at that address, and search for `archive` or `atlas`. The static demo does not need a backend.

To publish later, choose **Settings → Pages → Deploy from a branch → `main` → `/docs`**, if your GitHub plan supports Pages for private repositories. Pages can be public even when the source repo is private. Publishing is not enabled.
