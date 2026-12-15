# Rendering

`laratempl.Render(r, component)` accepts a Laravel request and a `templ.Component`, then returns a native HTML response.

`laratempl.RenderWithErrors(r, component, invalid)` renders a fragment with validation errors attached for the current response (HTTP 422). Use it for HTMX form swaps so `Error`, `HasError`, and `Errors` read `invalid` without a redirect flash. Use Laravel's `WithStatus` and `WithHeader` to customize it. Rendering buffers output per request, so a failed component returns an error through Laravel's normal response pipeline without sending partial HTML. The buffer grows with the output size.

Pass page data through typed component parameters. A layout can render its title and include `{ children... }` in its body. Call it like this from a page.

```templ
templ Profile(name string) {
    @layouts.App("Profile") {
        <h1>{ name }</h1>
    }
}
```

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

## Rendering outside HTTP

Call a component's `Render(ctx, w)` directly for file output, background work, or tests. Components using application-scoped asset helpers still need a Laravel application context. Request helpers require the context set by `laratempl.Render`; see each helper's behavior on missing requests.
