package laratempl

import (
	"context"

	"go.laravel.com/web"
)

type requestKey struct{}

// Request returns the Laravel request associated with a component render.
// It returns nil, false when the context carries no LaraTempl request.
func Request(ctx context.Context) (*web.Request, bool) {
	if ctx == nil {
		return nil, false
	}
	r, _ := ctx.Value(requestKey{}).(*web.Request)
	return r, r != nil
}
