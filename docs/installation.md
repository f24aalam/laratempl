# Installation

LaraTempl uses Go 1.27.5, Laravel Go v0.5.0, and templ v0.3.1118. Install LaraTempl in your Laravel Go application's module.

```sh
go get github.com/f24aalam/laratempl@v0.1.0
go get -tool github.com/a-h/templ/cmd/templ@v0.3.1118
```

In your bootstrap code, import `github.com/f24aalam/laratempl` and add `laratempl.New()` to the application's existing `laravel.Options.Packages` slice.

```go
Packages: []laravel.Package{
    laratempl.New(),
},
```

Go records the compiler in the application's `go.mod`. Run `go tool templ generate` from that module. In a buildable app, `laravel templ:install` or `go run . templ:install` can also register the tool.

For a local LaraTempl checkout, run these commands from your application's module and adjust the path to the checkout.

```sh
go mod edit -replace github.com/f24aalam/laratempl=../laratempl
go get github.com/f24aalam/laratempl@v0.0.0
```

See the [first component walkthrough](../README.md#render-your-first-component), [command reference](commands.md), and [generation fallback](limitations.md#template-generation-before-application-compilation).
