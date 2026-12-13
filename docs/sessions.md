# Sessions and flash messages

`Session[T](ctx, key) (T, bool)` reads a dot-path key using Laravel's native JSON decoding. It returns the zero value and false for a missing request, session, or key, a null value, a type mismatch, or a reserved or sensitive key. Use explicit keys for presentation data, including when reading objects with `Session[SomeType]`. Keep credentials and other private data in separate session keys. LaraTempl blocks underscore-prefixed roots, the validation error store, the authentication redirect path, and common credential fields.

In the handler, return `web.RedirectRoute("contact.index").With("status", "Message submitted.")`. Laravel reads flash and persistent values through the same API, so components use `Session` for both.

```templ
{{ status, ok := laratempl.Session[string](ctx, "status") }}
if ok {
    <p role="status">{ status }</p>
}
```

Reads do not consume the message. Laravel keeps a newly flashed item through the next session request and removes it when that request ends, unless the handler keeps or reflashes it. Session mutations belong in handlers. [Laravel sessions](https://laravel.com/go/docs/session)
