# LaraTempl

LaraTempl brings type-safe, compiled HTML components to Laravel Go. Write views with [templ](https://templ.guide/) and render them from Laravel handlers using your application's existing routes, validation, sessions, authentication, and Vite setup.

LaraTempl is an independent community integration.

**Beta Notice:** LaraTempl is currently in beta. As Laravel Go is also in beta, APIs and functionality may change as the framework evolves. Feedback, contributions, and bug reports are welcome.

## Why LaraTempl?

Pass data to components through Go parameters, reuse layouts, and catch template mistakes at build time. Laravel still handles the request and response lifecycle.

## Install

Use Go 1.27.5 with Laravel Go v0.4.0. In your application module, run:

```sh
go get github.com/f24aalam/laratempl@v0.1.0
go get -tool github.com/a-h/templ/cmd/templ@v0.3.1118
```

Import `github.com/f24aalam/laratempl` in your bootstrap code and add the package to your existing `laravel.Options`.

```go
Packages: []laravel.Package{
    laratempl.New(),
},
```

## Render your first component

From your application's directory, create a view.

```sh
laravel make:view Home
```

Edit `resources/views/home.templ`. In a new views directory it uses the `views` package.

```templ
package views

templ Home() {
    <h1>Hello, LaraTempl!</h1>
}
```

Run `go tool templ generate` to compile this file to Go. In your web route registration, import `app/resources/views` (replace `app` with your module name), `github.com/f24aalam/laratempl`, and `go.laravel.com/web`. Register a route, or change your existing home route's handler.

```go
route.Get("/", func(r *web.Request) *web.Response {
    return laratempl.Render(r, views.Home())
})
```

Run `go run . serve` and open the application in your browser. Each console command also works with `go run .` in place of `laravel`.

## Developer commands

| Command | Use |
| --- | --- |
| `laravel make:component Forms/Input` | Create a reusable component |
| `laravel make:layout App` | Create an HTML layout with a title and children |
| `laravel make:view Auth/Login` | Create a standalone view |
| `laravel templ:install` | Register templ as a Go tool |
| `laravel templ:generate` | Generate Go from templates |
| `laravel templ:watch --serve` | Watch templates and reload the standalone server on Unix |
| `laravel templ:fmt` | Format templates |

Run `go tool templ generate` directly when missing generated files prevent Laravel from compiling.

## Documentation

- [Installation](docs/installation.md) and [rendering](docs/rendering.md)
- [Named routes](docs/routing.md), [forms and validation](docs/forms.md), and [sessions](docs/sessions.md)
- [Authentication and authorization](docs/authentication.md)
- [Vite, static assets, and CSP](docs/assets.md)
- [Command reference](docs/commands.md) and [CLI limitations](docs/limitations.md)

## Contributing

See [CONTRIBUTING.md](CONTRIBUTING.md) to run the playground and verify changes. [CHANGELOG.md](CHANGELOG.md) tracks the unreleased work.

## License

LaraTempl is available under the [MIT License](LICENSE).
