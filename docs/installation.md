# Installation

LaraTempl uses Go 1.27.5, Laravel Go v0.3.0, and templ v0.3.1118. Install LaraTempl in your Laravel Go application's module.

```sh
go get github.com/f24aalam/laratempl
```

In your bootstrap code, import `github.com/f24aalam/laratempl` and add `laratempl.New()` to the application's existing `laravel.Options.Packages` slice.

```go
Packages: []laravel.Package{
    laratempl.New(),
},
```

From the application directory, run `laravel templ:install` to install the pinned official templ compiler under `.tools/templ-v0.3.1118/`. Add `.tools/` to your Git ignore rules. Use `go run . templ:install` if you work without the Laravel CLI.

For a local LaraTempl checkout, run these commands from your application's module and adjust the path to the checkout.

```sh
go mod edit -replace github.com/f24aalam/laratempl=../laratempl
go get github.com/f24aalam/laratempl@v0.0.0
```

See the [first component walkthrough](../README.md#render-your-first-component), [command reference](commands.md), and [generation fallback](limitations.md#template-generation-before-application-compilation).
