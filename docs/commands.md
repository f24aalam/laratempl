# Developer commands

## Scaffold templates

| Command | Destination |
| --- | --- |
| `laravel make:component Button` | `resources/views/components/button.templ` |
| `laravel make:component Forms/TextInput` | `resources/views/components/forms/text_input.templ` |
| `laravel make:layout App` | `resources/views/layouts/app.templ` |
| `laravel make:view Dashboard` | `resources/views/dashboard.templ` |
| `laravel make:view Auth/Login` | `resources/views/auth/login.templ` |

Each command takes one required name. Use `/` for nested directories and names like `UserCard`, `userCard`, `user_card`, or `user-card`. Filenames use snake_case and components are exported. Common initialisms retain their Go spelling, such as `HTTPServer` and `UserID`.

The generator reuses the destination's existing Go or templ package, or uses the directory name when the package is new. It rejects conflicting package declarations and symbols, preserves existing source and generated Go files, and rejects unsafe paths and symlink directories. Scaffolding publishes a complete file atomically and requires a destination filesystem that supports hard links. After scaffolding, run `laravel templ:generate`. The commands have no overwrite or automatic-generation flags.

Layouts include a title parameter and render children. If your application uses Vite, add `@laratempl.Vite(...)` in the head with your own entry points. [Vite and assets](assets.md)

## Compile and format templates

The Laravel Go CLI forwards application commands to the Laravel application. From the application directory you can also use `go run .`. Add `--help` to any command for Laravel's usage output. Run the built application binary in scripts that need the exact command exit status, since `go run` wraps application failures. [Laravel Go console](https://laravel.com/go/docs/console)

| Laravel command | Equivalent with Go | Purpose |
| --- | --- | --- |
| `laravel templ:install` | `go run . templ:install` | Install the pinned templ CLI inside the application |
| `laravel templ:generate [--file FILE]` | `go run . templ:generate [--file FILE]` | Compile the project's templates or one file |
| `laravel templ:watch [--serve]` | `go run . templ:watch [--serve]` | Regenerate on changes and optionally run the standalone Laravel server |
| `laravel templ:fmt [PATH]` | `go run . templ:fmt [PATH]` | Format templates in the project, a directory, or a single file |

`templ:install` runs `go get -tool` from the application's module and records the compiler in `go.mod`. It uses v0.3.1118 or the application's already selected newer templ version. The compiler and runtime ship in the same Go module, so Go selects a single version for both. Commit `go.mod` and `go.sum` after installing.

Use `go tool templ generate` and `go tool templ fmt` directly, or run the Laravel wrappers from a buildable application. `laravel templ:generate --file FILE` generates one template. `laravel templ:fmt [PATH]` formats a specific file or directory, and defaults to the module's application directory. `laravel templ:watch` delegates to `go tool templ generate --watch`. On Unix, add `--serve` to have templ run and restart the Laravel server.

See [CLI limitations](limitations.md) for the bootstrap-safe generation command and running watchers in separate terminals.
