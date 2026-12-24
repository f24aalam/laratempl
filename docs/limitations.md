# Framework and CLI limitations

## Template generation before application compilation

Laravel CLI v0.5.5 compiles the application before forwarding package commands. Use Go directly when missing or invalid generated source prevents the build.

```sh
go tool templ generate
```

If the tool is missing, first run `go get -tool github.com/a-h/templ/cmd/templ@v0.3.1118` from the application module. In an emergency, `go run github.com/a-h/templ/cmd/templ@v0.3.1118 generate` runs the pinned compiler without registering it.

Once generation succeeds, return to the standard Laravel commands.

Commit the playground's generated `*_templ.go` files alongside their source templates. Run generation outside watch mode from `examples/playground` to match the relative source paths used by CI.

## Development workflow

Laravel Go v0.5.0 has no documented package extension API for registering additional processes within `laravel dev`. Run the standalone watcher in a second terminal alongside your existing development workflow. The watcher updates generated Go files, which Laravel's dev process can pick up. [Laravel Go development](https://laravel.com/go/docs/development)

```sh
laravel templ:watch
```

On Unix, you can also run the watcher and standalone Laravel server together from the application directory.

```sh
laravel templ:watch --serve
```

Use `go run . templ:watch` or `go run . templ:watch --serve` if the Laravel CLI is unavailable. With `--serve`, templ restarts the server when generated Go or watched application source changes require a rebuild. Refresh the browser to see changes. Restart the watcher after changing `.env` so Laravel reloads the environment. Press Ctrl+C to stop the watcher and the server it started. [templ live reload](https://templ.guide/developer-tools/live-reload/)

On Windows, run the watcher and the development server in separate terminals. If the application uses the standalone server, start it with `go run . serve` and restart it when changes require a rebuild.

The upstream [CLI extension request](https://github.com/laravel/cli-releases/issues/15) tracks build-independent commands and configurable development processes.

## Framework boundaries

LaraTempl targets Laravel Go v0.5.0. See [authentication](authentication.md) for guard and policy limits, and [assets](assets.md) for native Vite and asset URL behavior. The starter kit is a separate planned project.
