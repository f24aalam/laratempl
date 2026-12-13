# Routing

Register names with Laravel's route builder and pass native URL parameters to `laratempl.Route`.

```go
route.Get("/hello/{name}", welcome.Hello).Name("hello")
```

```templ
<a href={ laratempl.Route(ctx, "hello", "name", "Ada / Grace", "ref", "nav") }>Greeting</a>
<a href={ laratempl.Route(ctx, "home") } class={ templ.KV("active", laratempl.RouteIs(ctx, "home")) }>Home</a>
```

`Route(ctx, name, params ...any)` accepts name/value pairs or a single `urls.Params`. Laravel encodes path values, omits absent optional segments, and adds extra parameters to the query string. Generated links use Laravel's request origin and routing configuration. The result is a `(templ.SafeURL, error)` after HTTP(S) validation and templ sanitization. Unknown names, bad or missing parameters, and a missing LaraTempl render request return errors. templ propagates those errors from URL attributes to Laravel through `Render`. Route generation requires a request from a booted Laravel application. `RouteIs(ctx, patterns ...string)` uses Laravel's `*` wildcard and returns false with no matched named route or no render request. [Laravel URL generation](https://laravel.com/go/docs/urls)
