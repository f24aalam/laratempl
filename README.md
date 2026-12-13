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

## Named routes

Register names with Laravel's route builder and pass native URL parameters to `laratempl.Route`.

```go
route.Get("/hello/{name}", welcome.Hello).Name("hello")
```

```templ
<a href={ laratempl.Route(ctx, "hello", "name", "Ada / Grace", "ref", "nav") }>Greeting</a>
<a href={ laratempl.Route(ctx, "home") } class={ templ.KV("active", laratempl.RouteIs(ctx, "home")) }>Home</a>
```

`Route(ctx, name, params ...any)` accepts name/value pairs or a single `urls.Params`. Laravel encodes path values, omits absent optional segments, and adds extra parameters to the query string. Generated links use Laravel's request origin and routing configuration. The result is a `(templ.SafeURL, error)` after HTTP(S) validation and templ sanitization. Unknown names, bad or missing parameters, and a missing LaraTempl render request return errors. templ propagates those errors from URL attributes to Laravel through `Render`. Route generation requires a request from a booted Laravel application. `RouteIs(ctx, patterns ...string)` uses Laravel's `*` wildcard and returns false with no matched named route or no render request. [Laravel URL generation](https://laravel.com/go/docs/urls)

## Validation and old input

In a handler, call `r.Validate[Form]()` and return `web.Fail(err)` on failure. For browser requests with a session, Laravel redirects back and flashes the validation errors and old input. JSON requests receive Laravel's validation response. `Errors(ctx, bag ...string)` returns the native ordered `validation.Errors` collection and `Errors(ctx).Messages("user.email")` retrieves all messages for a field. `Error(ctx, field, bag ...string)` returns the first message, and `HasError(ctx, field, bag ...string)` reports its presence. The optional bag selects a native named bag. The default bag is used when the argument is omitted or empty. Missing data returns nil, an empty string, or false respectively. These helpers read session-flashed errors. Inline errors attached to a native `web.View` stay in that view's context. [Laravel validation](https://laravel.com/go/docs/validation)

```templ
<input type="email" name="email" value={ laratempl.Old(ctx, "email") }/>
if laratempl.HasError(ctx, "email") {
    <p>{ laratempl.Error(ctx, "email") }</p>
}
```

`Old(ctx, field, fallback ...string)` reads Laravel's dot-path old input. A missing field, request, or session uses the first fallback, which defaults to an empty string. A submitted empty value stays empty. Strings, numbers, and booleans render as text, and structured values render as an empty string. LaraTempl suppresses common credential fields when reading. Laravel excludes its standard password fields when storing old input. Configure `web.Errors.DontFlash` for application-specific sensitive fields and any request secrets beyond those native defaults. Keep form fields and error messages in ordinary templ expressions so they are HTML-escaped. [Laravel views](https://laravel.com/go/docs/views)

## Session and flash messages

`Session[T](ctx, key) (T, bool)` reads a dot-path key using Laravel's native JSON decoding. It returns the zero value and false for a missing request, session, or key, a null value, a type mismatch, or a reserved or sensitive key. Use explicit keys for presentation data, including when reading objects with `Session[SomeType]`. Keep credentials and other private data in separate session keys. LaraTempl blocks underscore-prefixed roots, the validation error store, the authentication redirect path, and common credential fields.

In the handler, return `web.RedirectRoute("contact.index").With("status", "Message submitted.")`. Laravel reads flash and persistent values through the same API, so components use `Session` for both.

```templ
{{ status, ok := laratempl.Session[string](ctx, "status") }}
if ok {
    <p role="status">{ status }</p>
}
```

Reads do not consume the message. Laravel keeps a newly flashed item through the next session request and removes it when that request ends, unless the handler keeps or reflashes it. Session mutations belong in handlers. [Laravel sessions](https://laravel.com/go/docs/session)

## Authentication and authorization

The application configures authentication. Append `auth.Session[models.User]{}` after Laravel's session middleware on web routes, or use `auth.Via` for a request-authenticated route. Laravel resolves the user before the handler runs. A component rendered with `laratempl.Render` reads that same request's guard, including from nested components and layouts. Reads neither create sessions nor repeat provider lookups. [Laravel Go v0.2.0 authentication source](https://github.com/laravel/go-framework/tree/v0.2.0/auth)

```templ
templ UserMenu() {
    if laratempl.Guest(ctx) {
        <p>Please sign in.</p>
    }
    if laratempl.Authenticated(ctx) {
        if user, ok := laratempl.User[models.User](ctx); ok {
            <p>Signed in as { user.Name }</p>
        }
    }
}
```

`User[models.User](ctx)` returns `(*models.User, bool)`. Use the model type itself as the type argument. Laravel supplies a copy, and the application chooses which fields to render. Keep credential and token fields out of views.

Pass a native `auth.Ability` or `auth.GuestAbility` to `laratempl.Can` or `laratempl.Cannot`. Pass resource arguments to the application policy constructor, which captures them before Laravel evaluates the returned function. Ordinary abilities deny guests without calling the policy. A guest ability receives a nil user for a request with a guest guard. [Laravel Go v0.2.0 policy implementation](https://github.com/laravel/go-framework/blob/v0.2.0/auth/policy.go)

```templ
templ PostActions(post *models.Post) {
    {{
        canEdit, err := laratempl.Can(ctx, policies.UpdatePost(post))
        if err != nil {
            return err
        }
    }}
    if canEdit {
        <a href={ laratempl.Route(ctx, "posts.edit", post.ID) }>Edit</a>
    }
}
```

Use ordinary Go declarations and return errors from a templ code block. `laratempl.Render` forwards the error to Laravel, and it discards partial output.

| Condition | Status and user helpers | Authorization |
| --- | --- | --- |
| Missing request context or guard | Both status checks return false and `User` returns nil, false | Both checks return false with an error |
| Guest with a guard | `Guest` returns true and `User` returns nil, false | Laravel applies the ability's guest behavior |
| Different guard model type | Status checks still use the active guard and `User` returns nil, false | Both checks return false with an error |
| Normal policy denial | | `Can` returns false, nil and `Cannot` returns true, nil |
| Nil ability, policy error, or canceled evaluation | | Both checks return false with an error |
| Provider or request guard error | Laravel fails the request before rendering | Laravel fails the request before evaluating the policy |

The pinned framework supports one active guard per request. It has no named guard selector or configurable default guard name. Laravel's session middleware supplies the guard for a typical web request and `auth.Via` can supply a route-specific identity. Native policies use typed functions. There is no named gate registry, unknown-ability string lookup, or global before/after authorization hook in v0.2.0. Go checks policy constructor arguments at compile time, and policies can return errors for invalid runtime values. Laravel's own HTML view engine offers `auth`, `guest`, `user`, `can`, and `cannot` for native views.

**Presentation-layer authorization does not replace server-side enforcement.** Hiding an Edit or Delete control leaves its endpoint callable. Enforce authentication in middleware and authorization in handlers or form authorization methods, for example with `auth.Authenticate{}` and `auth.Authorize`. The consuming application owns identity and credential verification, login, logout, session regeneration, password management, and account management. Application scaffolding remains planned for the separate LaraTempl starter kit. LaraTempl has no dependency on it.

## Vite and public assets

Call `Vite` once in the layout with the CSS and JavaScript entry points configured in the application's Vite plugin. Laravel sees the same application context in nested components.

```templ
<head>
    <title>{ title }</title>
    @laratempl.Vite("resources/css/app.css", "resources/js/app.js")
</head>
```

- `Vite(entries ...string) templ.Component` renders Laravel's native script and stylesheet tags. A hot file, normally `public/hot`, selects the Vite development server and adds its client once per call. In production, Laravel reads `public/build/.vite/manifest.json` or `public/build/manifest.json` and emits versioned stylesheets, module preloads, and scripts in native order. It deduplicates production tags and preserves manifest integrity hashes when present.
- `ViteAsset(ctx context.Context, path string) (templ.SafeURL, error)` resolves a file processed by Vite. Configure the official plugin's `assets` option for images or fonts referenced only from templates. Laravel returns the development URL or the versioned URL rooted in its configured build directory.
- `Asset(ctx context.Context, path string) (templ.SafeURL, error)` generates a URL for a file served from Laravel's `public` directory. It uses Laravel's URL generator, which uses the current request origin when available and `APP_URL` outside HTTP. It does not look up or hash the file.

```templ
<img src={ laratempl.ViteAsset(ctx, "resources/images/logo.svg") } alt="Application logo"/>
<img src={ laratempl.Asset(ctx, "images/public-logo.svg") } alt="Public logo"/>
```

All three helpers need an application context, such as the inherited context in `laratempl.Render`, a Laravel job or command context, or `client.Context()` in a test. Components rendered directly with one of those contexts can also use the helpers. Pass local paths and keep the hot file and Vite build files under application control. The URL helpers reject unsafe paths and URL schemes. Missing application context, unreadable or invalid manifests, and missing production entries return errors. `laratempl.Render` forwards failures to Laravel and discards partial HTML.

Laravel Go v0.2.0 uses `vite.Vite.BuildDir`, `HotFile`, and `Cache` on its native service. Laravel normally enables caching outside debug mode, so restart the application after replacing its build or switching modes there. The pinned framework has no separate `ASSET_URL` configuration for public URLs or native Vite tags. In production, Vite tags use root-relative URLs. LaraTempl calls the native Vite service directly, so a missing manifest is an error and Laravel's native HTML view helper keeps its own missing-build fallback and debug reload behavior. Frontend builds and HMR are handled by Vite. [Laravel Go v0.2.0 Vite documentation](https://github.com/laravel/go-framework/blob/v0.2.0/docs/vite.md)

### CSP

`CSPNonce(ctx context.Context) string` reads the native nonce, or returns an empty string if the context has none. Use it in a normal templ attribute for application-authored inline scripts. Laravel's Vite tags automatically carry any nonce the application attaches with `vite.WithCSPNonce`. The application owns nonce generation and the matching CSP header. [Laravel Go v0.2.0 nonce implementation](https://github.com/laravel/go-framework/blob/v0.2.0/vite/vite.go)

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

Start from the repository root with Go 1.27.5 or later and Node.js 24 for the playground frontend. Create `.env` and generate the application key on first setup. If the playground is already configured, keep its existing `.env` and key.

```sh
go mod download
cd examples/playground
go mod download
cp .env.example .env
go run . key:generate
go run . templ:install
go run . templ:generate
npm ci
npm run dev
```

While Vite runs, start the Laravel server and templ watcher in a second terminal.

```sh
cd examples/playground
go run . templ:watch --serve
```

Open the playground on the origin configured in `APP_URL`. The welcome page loads the Vite CSS and JavaScript, a Vite-managed logo, and an SVG directly from `public/images`.

For a production build, stop Vite so it removes `public/hot`, then build the frontend and Go executable.

```sh
npm ci
npm run build
go build -o app .
```

Deploy the executable alongside `public/`, including `public/build/manifest.json`, the versioned files under `public/build/assets/`, and public images. Run the executable from that application directory with the application's production environment. The Vite files are served from disk.

With the standalone server running, open the contact page. Its nested request component displays `/contact`. The first form sends a POST and the second sends a POST that Laravel routes as a PUT. Both include the native CSRF field. On the first form, submit a blank name, an invalid email, or a message shorter than five characters to see Laravel redirect back with field errors and old input. Submit valid data to see a success message after the redirect, then reload to see it expire. The PUT form demonstrates method spoofing and returns its original simple update response. Navigation highlights the active named route. [Contact](http://localhost:8000/contact) · [Welcome](http://localhost:8000/) · [Greeting](http://localhost:8000/hello/Ada) · [Native view](http://localhost:8000/native)

The playground is an independent Go module with a replacement pointing to the repository root. It uses in-memory sessions. Its Go tests use temporary Vite fixtures and can run without frontend tooling. Run `go run . list` to discover the commands or `go run . templ:fmt` to format the playground templates.

Open [Authentication demo](http://localhost:8000/auth-demo) to see the guest view. The owner preview endpoint independently enforces Laravel authentication and the same native policy used by the UI. The standalone playground has no sign-in route. Run the feature tests to see owner, signed-in non-owner, and guest behavior, including provider failures, HTML escaping, and isolated browser sessions.

```sh
cd examples/playground
go test -v ./tests/feature -run TestAuthDemo
```

## Checks and contributions

Run these package and playground checks from the repository root.

```sh
go test ./...
go vet ./...
(cd examples/playground && go test ./... && go vet ./... && go build ./...)
```

The playground feature suite uses Laravel's HTTP test client and real middleware. It clears the client's default same-origin Fetch Metadata header to exercise the token fallback, checks rejection of missing, invalid, and cross-session tokens, and submits a POST form override to the PUT route. It also checks validation redirects, old-input exclusions, escaped messages, one-request flash expiration, and independent browser sessions.

The separate frontend CI job installs the playground's locked npm dependencies, builds with Vite, and uses Laravel's HTTP client to fetch the generated CSS, JavaScript, and SVG plus the public SVG. Run the same smoke test from the playground after building.

```sh
LARATEMPL_TEST_VITE_BUILD="$PWD" go test ./tests/feature -run '^TestBuiltFrontend$' -count=1
```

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
