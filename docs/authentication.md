# Authentication and authorization

The application configures authentication. With Laravel Go v0.4.0, the user model implements `auth.Authenticatable` with value-receiver methods `AuthIdentifier`, `AuthPassword`, and `AuthRememberToken`. Return the same identifier text as before to preserve existing sessions. Append `auth.Session[models.User]{}` after Laravel's session middleware on web routes, or use `auth.Via` for a request-authenticated route. Laravel resolves the user before the handler runs. A component rendered with `laratempl.Render` reads that same request's guard, including from nested components and layouts. Reads neither create sessions nor repeat provider lookups. [Laravel Go v0.4.0 authentication source](https://github.com/laravel/go-framework/tree/v0.4.0/auth)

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

Pass a native `auth.Ability` or `auth.GuestAbility` to `laratempl.Can` or `laratempl.Cannot`. Pass resource arguments to the application policy constructor, which captures them before Laravel evaluates the returned function. Ordinary abilities deny guests without calling the policy. A guest ability receives a nil user for a request with a guest guard. [Laravel Go v0.4.0 policy implementation](https://github.com/laravel/go-framework/blob/v0.4.0/auth/policy.go)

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

The pinned framework supports one active guard per request. It has no named guard selector or configurable default guard name. Laravel's session middleware supplies the guard for a typical web request and `auth.Via` can supply a route-specific identity. Native policies use typed functions. There is no named gate registry, unknown-ability string lookup, or global before/after authorization hook in v0.4.0. Go checks policy constructor arguments at compile time, and policies can return errors for invalid runtime values. Laravel's own HTML view engine offers `auth`, `guest`, `user`, `can`, and `cannot` for native views.

**Presentation-layer authorization does not replace server-side enforcement.** Hiding an Edit or Delete control leaves its endpoint callable. Enforce authentication in middleware and authorization in handlers or form authorization methods, for example with `auth.Authenticate{}` and `auth.Authorize`. The consuming application owns identity and credential verification, login, logout, session regeneration, password management, and account management. Application scaffolding remains planned for the separate LaraTempl starter kit. LaraTempl has no dependency on it.
