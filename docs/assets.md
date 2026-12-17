# Vite and public assets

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

Laravel Go v0.4.0 uses `vite.Vite.BuildDir`, `HotFile`, and `Cache` on its native service. Laravel normally enables caching outside debug mode, so restart the application after replacing its build or switching modes there. The pinned framework has no separate `ASSET_URL` configuration for public URLs or native Vite tags. In production, Vite tags use root-relative URLs. LaraTempl calls the native Vite service directly, so a missing manifest is an error and Laravel's native HTML view helper keeps its own missing-build fallback and debug reload behavior. Frontend builds and HMR are handled by Vite. [Laravel Go v0.4.0 Vite documentation](https://github.com/laravel/go-framework/blob/v0.4.0/docs/vite.md)

## CSP

`CSPNonce(ctx context.Context) string` reads the native nonce, or returns an empty string if the context has none. Use it in a normal templ attribute for application-authored inline scripts. Laravel's Vite tags automatically carry any nonce the application attaches with `vite.WithCSPNonce`. The application owns nonce generation and the matching CSP header. [Laravel Go v0.4.0 nonce implementation](https://github.com/laravel/go-framework/blob/v0.4.0/vite/vite.go)

## Playground

See the [playground setup and production smoke test](../CONTRIBUTING.md#playground).
