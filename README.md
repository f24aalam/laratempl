# Laravel Go templ

Laravel Go templ renders [templ](https://templ.guide/) components from Laravel Go handlers and registers console commands for the official templ CLI. It uses the original templ engine and component interface. The integration is experimental while Laravel Go is in beta.

| Dependency | Supported version |
| --- | --- |
| Go | 1.27 or later |
| Laravel Go (`go.laravel.com`) | `v0.2.0` |
| templ runtime and CLI (`github.com/a-h/templ`) | `v0.3.960` |

## Add it to an application

From the application module, use a Git revision containing the correctly named Go module. Replace `REVISION` with its commit SHA or tag.

```sh
go get github.com/f24aalam/laravel-go-templ@REVISION
```

To develop against a local checkout before that revision is available remotely, use a local replacement.

```sh
go mod edit -replace github.com/f24aalam/laravel-go-templ=../laravel-go-templ
go get github.com/f24aalam/laravel-go-templ@v0.0.0
```

In the application's `bootstrap/app.go`, import `"github.com/f24aalam/laravel-go-templ"` and add the package to the existing `laravel.Options.Packages` field.

```go
Packages: []laravel.Package{
    templ.New(),
},
```

An application with module name `app` can render a compiled component like this.

```go
package welcome

import (
    "app/resources/views"

    "github.com/f24aalam/laravel-go-templ"
    "go.laravel.com/web"
)

func Show(r *web.Request) *web.Response {
    return templ.Render(r, views.Welcome())
}
```

`Render` passes the HTTP request context to the component and returns a Laravel HTML response. Use Laravel's `WithStatus` and `WithHeader` methods to customize it. Rendering is buffered per request. Laravel handles errors, including a nil component interface, and receives the HTML only after successful rendering. You can use `Render` independently of console registration.

When both packages appear in one Go file, alias the original templ runtime.

```go
import (
    gotempl "github.com/a-h/templ"
    "github.com/f24aalam/laravel-go-templ"
)
```

Supply a `gotempl.Component` directly to `templ.Render`.

## Console commands

The Laravel Go CLI forwards application commands to the Laravel application. From the application directory you can also use `go run .`. Add `--help` to any command for Laravel's usage output. Run the built application binary in scripts that need the exact command exit status, since `go run` wraps application failures. [Laravel Go console](https://laravel.com/go/docs/console)

| Laravel command | Equivalent with Go | Purpose |
| --- | --- | --- |
| `laravel templ:install` | `go run . templ:install` | Install the pinned templ CLI inside the application |
| `laravel templ:generate [--file FILE]` | `go run . templ:generate [--file FILE]` | Compile the project's templates or one file |
| `laravel templ:watch [--serve]` | `go run . templ:watch [--serve]` | Regenerate on changes and optionally run the standalone Laravel server |
| `laravel templ:fmt [PATH]` | `go run . templ:fmt [PATH]` | Format templates in the project, a directory, or a single file |

`templ:install` uses Go to install the official CLI in `.tools/templ-v0.3.960/` and reuses a matching installation. Add `.tools/` to the application's Git ignore rules. Setup leaves the application's source and module files untouched. Generation and formatting resolve paths from the Laravel application's base directory and use templ's recursive discovery by default. A Laravel convention is to group templates under `resources/views/components/`, `resources/views/layouts/` and `resources/views/pages/`. Keep Go package and directory names consistent with the application's imports. [templ CLI](https://templ.guide/developer-tools/cli/)

## First generation and recovery

Both `laravel templ:generate` and `go run . templ:generate` require a compilable application. If a checkout has missing, invalid, or stale generated Go files, run the official CLI directly from the application root. This works before Laravel can boot and is safe to use in CI.

```sh
go run github.com/a-h/templ/cmd/templ@v0.3.960 generate
```

Commit the playground's generated `*_templ.go` files alongside their source templates. Run generation outside watch mode before committing to verify the normal build output.

## Development workflow

On Unix, run a single watcher and standalone Laravel server from the application directory.

```sh
go run . templ:watch --serve
```

This uses templ's built-in watch mode with Laravel's `go run . serve` command. Template edits regenerate components, and templ restarts the server when generated Go or watched application source changes require a rebuild. Refresh the browser to see changes. Restart the watcher after changing `.env` so Laravel reloads the environment. Press Ctrl+C to stop the watcher and the server it started. [templ live reload](https://templ.guide/developer-tools/live-reload/)

Laravel Go v0.2.0 exposes no package hook for adding this generator to `laravel dev`. If your application already uses `laravel dev` for a server, queue, or frontend assets, run `go run . templ:watch` in a second terminal. The watcher updates the generated Go files, which Laravel's dev process can pick up. Use the same two-terminal setup on Windows. For an application without the `laravel dev` frontend configuration, start the standalone server with `go run . serve` and restart it after changes that require rebuilding. [Laravel Go development](https://laravel.com/go/docs/development)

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

With the standalone server running, open the welcome page, typed greeting, or native Laravel view. [Welcome](http://localhost:8000/) · [Greeting](http://localhost:8000/hello/Ada) · [Native view](http://localhost:8000/native)

The playground is an independent Go module with a replacement pointing to the repository root. It uses in-memory sessions and needs no frontend tooling. Run `go run . list` to discover the commands or `go run . templ:fmt` to format the playground templates.

## Checks and contributions

Run these package and playground checks from the repository root.

```sh
go test ./...
go vet ./...
(cd examples/playground && go test ./... && go vet ./... && go build ./...)
```

Run `go test -race ./...` in both modules on platforms supported by the Go race detector. To run the root tests that exercise the real templ CLI, provide an absolute path to the pinned executable. The ordinary test suite needs no network access for command tests. Provisioning the executable may require downloading the CLI's Go dependencies.

```sh
tool_dir="$(mktemp -d)"
GOBIN="$tool_dir" go install github.com/a-h/templ/cmd/templ@v0.3.960
TEMPL_TEST_BIN="$tool_dir/templ" go test ./...
```

Keep changes focused and include regression tests for behavior changes. Format Go source with `gofmt` and templates with `templ:fmt`. Regenerate and commit any changed playground views. CI checks generation, formatting, static analysis, tests, race detection, the playground build, and CLI command discovery.

## Limitations

Buffered rendering uses memory proportional to the output size. Laravel native view helpers work through Laravel's view engine. Automatic templ generation inside `laravel dev` remains future work. The package supplies the console and rendering integration described above.

Licensed under the [MIT License](LICENSE). The [playground scaffold's license notice](examples/playground/LICENSE.md) is included with the example.
