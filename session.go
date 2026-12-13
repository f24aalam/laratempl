package laratempl

import (
	"context"
	"strings"
)

// Session reads a template-facing value from the current Laravel session,
// including values written with Flash or a redirect's With method. It returns
// the zero value and false for missing context, absent or nil values, decode
// failures, and reserved or sensitive keys. Reading leaves flash data intact.
func Session[T any](ctx context.Context, key string) (T, bool) {
	r, ok := Request(ctx)
	if !ok || !r.HasSession() || !templateSessionKey(key) {
		var zero T
		return zero, false
	}
	return r.Session().Value[T](key)
}

// Laravel reserves underscore-prefixed roots for data such as authentication,
// OAuth and old input. Validation errors have a dedicated accessor.
func templateSessionKey(key string) bool {
	root, _, _ := strings.Cut(key, ".")
	return root != "" && !strings.HasPrefix(root, "_") && root != "errors" &&
		key != "url" && key != "url.intended" && !strings.HasPrefix(key, "url.intended.") && !sensitivePath(key)
}
