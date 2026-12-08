# laravel-go-templ

`laravel-go-templ` renders [templ](https://templ.guide/) components from [Laravel Go](https://laravel.com/go/docs/views) handlers. templ compiles HTML components into Go, so component parameters, layout composition, and data passed by handlers are checked by the Go compiler. The result is a native Laravel response that you can customize with the usual status and header methods.

**Status: experimental.** Laravel Go is in beta. This package covers server-rendered HTML and may change as Laravel's APIs evolve.

| Dependency | Supported version |
| --- | --- |
| Go | 1.27 or later |
| Laravel Go (`go.laravel.com`) | `v0.2.0` |
| templ runtime and CLI (`github.com/a-h/templ`) | `v0.3.960` |

## Install from a local checkout

The project is unpublished. `example.com/laravel-go-templ` is the temporary module path because the repository has no Git remote. From your application's module directory, add a local replacement and the pinned dependencies. Adjust the relative path to point to your checkout.

```sh
go mod edit -replace example.com/laravel-go-templ=../laravel-go-templ
go get example.com/laravel-go-templ@v0.0.0 go.laravel.com@v0.2.0 github.com/a-h/templ@v0.3.960
```

In `bootstrap/app.go`, import `example.com/laravel-go-templ` and add `laraveltempl.New()` to the `Packages` field of the returned `laravel.Options`.

```go
Packages: []laravel.Package{laraveltempl.New()},
```

Registration is optional. `New` implements Laravel's package contract and its registration hook returns successfully without adding any runtime configuration. The adapter only needs the handler's request and a component.

## Render a component

For an application with module name `app`, a handler can import compiled components from `app/resources/views`.

```go
package welcome

import (
    "net/http"

    "app/resources/views"
    "example.com/laravel-go-templ"
    "go.laravel.com/web"
)

func Show(r *web.Request) *web.Response {
    return laraveltempl.Render(r, views.Welcome(r.PathValue("name"), nil)).
        WithStatus(http.StatusOK).
        WithHeader("Cache-Control", "no-store")
}
```

`Render` passes the HTTP request context to the component and returns a `text/html; charset=utf-8` response. On a rendering error or nil component interface, it passes the error to Laravel's error handler. The output is buffered per request and only added to the response after rendering succeeds. A component that successfully writes nothing produces an empty HTML response.

## Playground

Run these commands from the repository root.

```sh
make setup
make dev
```

`make setup` downloads both modules' dependencies, installs the pinned templ CLI into `.tools/`, and creates the playground's local `.env` with a Laravel-generated application key on first run. `make dev` uses templ's built-in watch mode with Laravel's standalone `serve` command. Refresh the browser to see template edits and restart `make dev` after editing the adapter in the root module. Open [http://localhost:8000](http://localhost:8000) for the welcome page, [/hello/Ada](http://localhost:8000/hello/Ada) for a typed greeting, and [/native](http://localhost:8000/native) for a Laravel native view.

The playground was adapted from a local copy of the official Laravel Go v0.2.0 scaffold. It keeps the scaffold's `app` module, bootstrap, routes, handlers, resources, and test layout. It uses in-memory sessions and needs only Go and Make for development. The playground's `go.mod` points to the root package through `replace example.com/laravel-go-templ => ../..`.

| Command | What it does |
| --- | --- |
| `make setup` | Prepare dependencies, the templ CLI, and local app configuration |
| `make generate` | Compile the playground's `.templ` files to Go |
| `make dev` | Regenerate on edits and serve the playground |
| `make test-unit` | Run adapter tests in the root module |
| `make test-integration` | Run playground tests through Laravel's HTTP test client |
| `make test` | Run both suites |
| `make fmt` | Format Go and templ files |
| `make vet` | Run `go vet` in both modules |
| `make build` | Regenerate and build the playground binary at `.build/playground` |
| `make check` | Generate, check formatting, vet, test, and build |

Generated `*_templ.go` files are tracked so the playground builds with Go alone. For example, after setup, run `go run . serve` from `examples/playground` for a server without the watcher. CI regenerates the files and checks for drift.

## Repository structure

- `package.go` and `render.go` hold the registration hook and response adapter. Their tests live alongside them.
- `examples/playground/` is a standalone Laravel Go module. Its `resources/views/` contains templ views, a shared layout and component, and the native HTML view. Its `tests/feature/` exercises the real routing pipeline.
- `Makefile` and `.github/workflows/ci.yml` define the local and CI checks.

## Limitations and contributing

Rendering is buffered, so memory use grows with the size of the rendered page. The adapter renders typed components. Laravel native view helpers are available through Laravel's native view engine.

Keep changes focused, add regression tests for behavior changes, and run `make fmt && make check` before opening a contribution. Include any changes to generated templ files. To run the race detector on a supported platform, run `go test -race ./...` in the root and again in `examples/playground`.

Licensed under the [MIT License](LICENSE). The [playground scaffold's license notice](examples/playground/LICENSE.md) is included with the example.
