# Forms and validation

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

- **CSRF.** Laravel Go's default web middleware accepts GET, HEAD, and OPTIONS, checks `Sec-Fetch-Site` for same-origin submissions, and falls back to the session token in `_token`, `X-CSRF-TOKEN`, or `X-XSRF-TOKEN`. When the Fetch Metadata check fails, a valid token still permits the request. A missing or mismatched fallback token yields HTTP 403 with `X-CSRF-Error: token-mismatch`. In Go error handlers, use `errors.Is(err, middleware.ErrCSRFTokenMismatch)` to distinguish it from other 403 responses. With Laravel's `OriginOnly` option, omit the CSRF field. Laravel returns 403 for a Fetch Metadata mismatch in that mode. [Laravel Go CSRF protection](https://laravel.com/go/docs/csrf)
- **`laratempl.CSRF()`.** Use it in forms that submit to your application on routes with the default web middleware. It renders the escaped session token in a hidden `_token` field. A missing request, session, or token returns a render error and writes no field.
- **`laratempl.Method(method)`.** Use it in a POST form for a PUT, PATCH, or DELETE route. The helper accepts those methods case-insensitively and emits the uppercase value in a hidden `_method` field. Other values return a render error and write no field. Laravel's default global middleware applies the override before routing, and the web route still runs its CSRF middleware. Place the field before file inputs in multipart forms. [Laravel Go routing](https://laravel.com/go/docs/routing)

## Validation and old input

In a handler, call `r.Validate[Form]()` and return `web.Fail(err)` on failure. For browser requests with a session, Laravel redirects back and flashes the validation errors and old input. JSON requests receive Laravel's validation response. `Errors(ctx, bag ...string)` returns the native ordered `validation.Errors` collection and `Errors(ctx).Messages("user.email")` retrieves all messages for a field. `Error(ctx, field, bag ...string)` returns the first message, and `HasError(ctx, field, bag ...string)` reports its presence. The optional bag selects a native named bag. The default bag is used when the argument is omitted or empty. Missing data returns nil, an empty string, or false respectively. These helpers read session-flashed errors. Inline errors attached to a native `web.View` stay in that view's context. [Laravel validation](https://laravel.com/go/docs/validation)

```templ
<input type="email" name="email" value={ laratempl.Old(ctx, "email") }/>
if laratempl.HasError(ctx, "email") {
    <p>{ laratempl.Error(ctx, "email") }</p>
}
```

`Old(ctx, field, fallback ...string)` reads Laravel's dot-path old input. A missing field, request, or session uses the first fallback, which defaults to an empty string. A submitted empty value stays empty. Strings, numbers, and booleans render as text, and structured values render as an empty string. LaraTempl suppresses common credential fields when reading. Laravel excludes its standard password fields when storing old input. Configure `web.Errors.DontFlash` for application-specific sensitive fields and any request secrets beyond those native defaults. Keep form fields and error messages in ordinary templ expressions so they are HTML-escaped. [Laravel views](https://laravel.com/go/docs/views)
