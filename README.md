# LaraTempl

LaraTempl renders templ components from Laravel Go handlers, gives components access to the current request, and exposes Laravel's native form security conventions. It also registers Laravel console commands for the official templ CLI. [Repository](https://github.com/f24aalam/laratempl) · [templ documentation](https://templ.guide/)

| Dependency | Supported version |
| --- | --- |
| Go | 1.27 or later |
| Laravel Go (`go.laravel.com`) | `v0.2.0` |
| templ runtime and CLI (`github.com/a-h/templ`) | `v0.3.960` |

## Add it to an application

From your application's Go module, install LaraTempl from the repository's `main` branch. To pin a specific version, replace `main` with a commit SHA or tag.

```sh
go get github.com/f24aalam/laratempl@main
```

To develop against a local checkout, use a local replacement.

```sh
go mod edit -replace github.com/f24aalam/laratempl=../laratempl
go get github.com/f24aalam/laratempl@v0.0.0
```

In the application's `bootstrap/app.go`, import `"github.com/f24aalam/laratempl"` and add the package to the existing `laravel.Options.Packages` field.

```go
Packages: []laravel.Package{
    laratempl.New(),
},
```

An application with module name `app` can render a compiled component like this.

```go
package welcome

import (
    "app/resources/views"

    "github.com/f24aalam/laratempl"
    "go.laravel.com/web"
)

func Show(r *web.Request) *web.Response {
    return laratempl.Render(r, views.Welcome())
}
```

`Render` accepts a `templ.Component` and returns a native Laravel HTML response. Use `WithStatus` and `WithHeader` to customize it. Rendering is buffered per request. Laravel handles failures, including a nil component interface, and receives the HTML only after successful rendering. You can use `Render` independently of console registration.

The Laravel integration imports as `laratempl`, and the original runtime imports as `templ`. Both names can be used together in generated component files.

## Request context

`laratempl.Request(ctx)` returns the original Laravel request available during `laratempl.Render`, including in nested components and layouts. The render context inherits the HTTP request's values, cancellation, and deadline. The accessor returns `nil, false` outside a LaraTempl render. Pass business data through typed component parameters.

```templ
package views

import "github.com/f24aalam/laratempl"

templ RequestInformation() {
    if request, ok := laratempl.Request(ctx); ok {
        <p>{ request.URL.Path }</p>
    }
}
```

## Forms and native security

```templ
package views

import "github.com/f24aalam/laratempl"

templ EditContact() {
    <form method="POST" action="/contact">
        @laratempl.Method("PUT")
        @laratempl.CSRF()
        <button type="submit">Update</button>
    </form>
}
```

- **CSRF.** Laravel Go v0.2.0's default web middleware accepts GET, HEAD, and OPTIONS, checks `Sec-Fetch-Site` for same-origin submissions, and falls back to the session token in `_token`, `X-CSRF-TOKEN`, or `X-XSRF-TOKEN`. When the Fetch Metadata check fails, a valid token still permits the request. A missing or mismatched fallback token yields HTTP 419. With Laravel's `OriginOnly` option, omit the CSRF field. Laravel returns 403 for a Fetch Metadata mismatch in that mode. [Laravel Go CSRF protection](https://laravel.com/go/docs/csrf)
- **`laratempl.CSRF()`.** Use it in forms that submit to your application on routes with the default web middleware. It renders the escaped session token in a hidden `_token` field. A missing request, session, or token returns a render error and writes no field.
- **`laratempl.Method(method)`.** Use it in a POST form for a PUT, PATCH, or DELETE route. The helper accepts those methods case-insensitively and emits the uppercase value in a hidden `_method` field. Other values return a render error and write no field. Laravel's default global middleware applies the override before routing, and the web route still runs its CSRF middleware. Place the field before file inputs in multipart forms. [Laravel Go routing](https://laravel.com/go/docs/routing)

## Console commands

The Laravel Go CLI forwards application commands to the Laravel application. From the application directory you can also use `go run .`. Add `--help` to any command for Laravel's usage output. Run the built application binary in scripts that need the exact command exit status, since `go run` wraps application failures. [Laravel Go console](https://laravel.com/go/docs/console)

| Laravel command | Equivalent with Go | Purpose |
| --- | --- | --- |
| `laravel templ:install` | `go run . templ:install` | Install the pinned templ CLI inside the application |
| `laravel templ:generate [--file FILE]` | `go run . templ:generate [--file FILE]` | Compile the project's templates or one file |
| `laravel templ:watch [--serve]` | `go run . templ:watch [--serve]` | Regenerate on changes and optionally run the standalone Laravel server |
| `laravel templ:fmt [PATH]` | `go run . templ:fmt [PATH]` | Format templates in the project, a directory, or a single file |

`templ:install` uses Go to install the official CLI in `.tools/templ-v0.3.960/` and reuses a matching installation. Add `.tools/` to the application's Git ignore rules. Setup leaves the application's source and module files untouched. Generation and formatting resolve paths from the Laravel application's base directory and use templ's recursive discovery by default. A Laravel convention is to group templates under `resources/views/components/`, `resources/views/layouts/` and `resources/views/pages/`. Keep Go package and directory names consistent with the application's imports. [templ CLI](https://templ.guide/developer-tools/cli/)

## Known Laravel CLI Limitations

### Template generation before application compilation

Laravel Go compiles the application before running package-registered console commands. If generated `*_templ.go` files are missing or invalid, `laravel templ:generate` may fail before the command can execute. Run the official generator directly from the application directory to recover or generate views in CI.

```sh
go run github.com/a-h/templ/cmd/templ@v0.3.960 generate
```

If you already ran `templ:install`, you can run the installed binary directly.

```sh
.tools/templ-v0.3.960/templ generate
```

Once generation succeeds, return to the standard Laravel commands.

Commit the playground's generated `*_templ.go` files alongside their source templates. Run generation outside watch mode from `examples/playground` to match the relative source paths used by CI.

### Development workflow

Laravel Go v0.2.0 has no documented package extension API for registering additional processes within `laravel dev`. Run the standalone watcher in a second terminal alongside your existing development workflow. The watcher updates generated Go files, which Laravel's dev process can pick up. [Laravel Go development](https://laravel.com/go/docs/development)

```sh
laravel templ:watch
```

On Unix, you can also run the watcher and standalone Laravel server together from the application directory.

```sh
laravel templ:watch --serve
```

Use `go run . templ:watch` or `go run . templ:watch --serve` if the Laravel CLI is unavailable. With `--serve`, templ restarts the server when generated Go or watched application source changes require a rebuild. Refresh the browser to see changes. Restart the watcher after changing `.env` so Laravel reloads the environment. Press Ctrl+C to stop the watcher and the server it started. [templ live reload](https://templ.guide/developer-tools/live-reload/)

On Windows, run the watcher and the development server in separate terminals. If the application uses the standalone server, start it with `go run . serve` and restart it when changes require a rebuild.

We intend to adopt native CLI and development workflow extension points as Laravel Go makes them available.

## Playground

Start from the repository root with Go 1.27 or later. Create `.env` and generate the application key on first setup. If the playground is already configured, keep its existing `.env` and key.

```sh
go mod download
cd examples/playground
go mod download
cp .env.example .env
go run . key:generate
go run . templ:install
go run . templ:generate
go run . templ:watch --serve
```

With the standalone server running, open the contact page. Its nested request component displays `/contact`. The first form sends a POST and the second sends a POST that Laravel routes as a PUT. Both include the native CSRF field and return a simple success message. [Contact](http://localhost:8000/contact) · [Welcome](http://localhost:8000/) · [Greeting](http://localhost:8000/hello/Ada) · [Native view](http://localhost:8000/native)

The playground is an independent Go module with a replacement pointing to the repository root. It uses in-memory sessions and needs no frontend tooling. Run `go run . list` to discover the commands or `go run . templ:fmt` to format the playground templates.

## Checks and contributions

Run these package and playground checks from the repository root.

```sh
go test ./...
go vet ./...
(cd examples/playground && go test ./... && go vet ./... && go build ./...)
```

The playground feature suite uses Laravel's HTTP test client and real middleware. It clears the client's default same-origin Fetch Metadata header to exercise the token fallback, checks rejection of missing, invalid, and cross-session tokens, and submits a POST form override to the PUT route.

Run `go test -race ./...` in both modules on platforms supported by the Go race detector. To run the root tests that exercise the real templ CLI, provide an absolute path to the pinned executable. The ordinary test suite needs no network access for command tests. Provisioning the executable may require downloading the CLI's Go dependencies.

```sh
tool_dir="$(mktemp -d)"
GOBIN="$tool_dir" go install github.com/a-h/templ/cmd/templ@v0.3.960
TEMPL_TEST_BIN="$tool_dir/templ" go test ./...
```

Keep changes focused and include regression tests for behavior changes. Format Go source with `gofmt` and templates with `templ:fmt`. Regenerate and commit any changed playground views. CI checks generation, formatting, static analysis, tests, race detection, the playground build, and CLI command discovery.

## Limitations

Buffered rendering uses memory proportional to the output size. Other Laravel native view helpers are available through Laravel's view engine.

Licensed under the [MIT License](LICENSE). The [playground scaffold's license notice](examples/playground/LICENSE.md) is included with the example.
