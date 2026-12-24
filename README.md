# LaraTempl

LaraTempl renders typed [templ](https://templ.guide/) components as HTML responses in Laravel Go. It is a community package in beta.

## Install

Use Go 1.27.5 or newer and Laravel Go v0.5.x. From your application's Go module, run:

```sh
go get github.com/f24aalam/laratempl@latest
go get -tool github.com/a-h/templ/cmd/templ@v0.3.1118
```

In `bootstrap/app.go`, import `github.com/f24aalam/laratempl` and add `laratempl.New()` to `laravel.Options.Packages` to enable the CLI commands.

```go
Packages: []laravel.Package{
    laratempl.New(),
},
```

## Render your first component

**1.** Create `resources/views/hello.templ`:

```templ
package views

templ Hello(name string) {
    <h1>Hello, { name }!</h1>
}
```

**2.** Run `go tool templ generate` after creating or editing a template.

**3.** In `routes/web.go`, add these imports. Replace `app` with the module name from `go.mod`.

```go
import (
    "app/resources/views"
    "github.com/f24aalam/laratempl"
    "go.laravel.com/web"
)
```

Add the route inside `Web`:

```go
route.Get("/hello/{name}", func(r *web.Request) *web.Response {
    return laratempl.Render(r, views.Hello(r.PathValue("name")))
})
```

**4.** Run `go mod tidy`, then `go run . serve`. Open `/hello/Ada` to see **Hello, Ada!**

## Guides

- [Installation](docs/installation.md) · [CLI commands](docs/commands.md) · [Rendering and request context](docs/rendering.md)
- [Forms and validation](docs/forms.md) · [Sessions](docs/sessions.md) · [Authentication](docs/authentication.md) · [Vite and assets](docs/assets.md)
- [All guides](docs/README.md) · [Example app](examples/playground) · [Contributing](CONTRIBUTING.md) · [Changelog](CHANGELOG.md)

[MIT License](LICENSE)
