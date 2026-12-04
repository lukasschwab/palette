# palette

Minimal, vibe-coded command-palette implementation for Go `html/template` apps.
`href` is currently the only supported command action, so this is for fast
navigation rather than interactivity.

`palette` renders a standard [`<dialog>`
element](https://developer.mozilla.org/en-US/docs/Web/HTML/Reference/Elements/dialog)
with minimal inline CSS and JavaScript.

Doesn't seem fit for your production use-case? Probably because this is designed
for extremely basic single-user apps. Hand-writing this README was indulgent.

## Usage

Somewhere in your HTML template, add the standalone palette subtemplate. For
example, in [page.tmpl](./demo/page.tmpl):

```gotemplate
<body>
    {{template "palette" .Palette}}
    <h1>Arbitrary page</h1>
    <p>Press <kbd>⌘/Ctrl</kbd>+<kbd>K</kbd> to open the command palette.</p> 
</body>
```

The palette opens with Cmd/Ctrl+K and renders no visible trigger. If your page
needs a button, add one before the palette template call:

```html
<button type="button" data-go-palette-open aria-haspopup="dialog" aria-controls="go-palette" hidden>Commands</button>
```

The palette reveals the button when its script initializes.

After you parse that template, mix in `palette.Template`:

```go
t := template.Must(template.New("demo").Parse(page))
template.Must(t.Parse(palette.Template))
```

Provide `palette.Options` alongside your other template parameters when you
execute it: 

```go
t.Execute(out, struct{
    Palette palette.Options
}{
    Palette: palette.Options{
        // Declare static commands.
        Commands: []palette.Command{
            {Label: "Unread items", Href: "/items", Keywords: "inbox new"},
            {Label: "Manage feeds", Href: "/feeds", Keywords: "rss subscriptions"},
        },
        // Add dynamic commands through a search endpoint returning a 
        // JSON-encoded []palette.Result.
        SearchURL: "/api/search",
    },
})
```

Override the default palette styles with CSS.

> [!TIP]
> For a complete demo with static commands and style overrides, see usage in
> [./demo](./demo) which generates [./demo/generated](./demo/generated).
> 
> Regenerate the demo with `go generate ./...`.

### Search

To add dynamic commands to the palette, define a nonempty
`palette.Options.SearchURL` endpoint on the same origin, e.g. `"/api/search"`.

That endpoint must handle `GET` requests. It receives text queries as the
URL-encoded query parameter `q`. It returns a JSON-encoded array of
`palette.Result`s:

```json
[{"label":"Claude Monet","href":"/artists/42"}]
```

