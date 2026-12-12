package laratempl

import (
	"bytes"
	"context"
	"errors"
	"fmt"

	"github.com/a-h/templ"
	"go.laravel.com/web"
)

// Render renders component in a context derived from r and returns an HTML
// response. Components can retrieve r with Request. If rendering fails or
// component is nil, Laravel handles the error.
func Render(r *web.Request, component templ.Component) *web.Response {
	if component == nil {
		return web.Fail(errors.New("laratempl: nil component"))
	}

	var body bytes.Buffer
	ctx := context.WithValue(r.Context(), requestKey{}, r)
	if err := component.Render(ctx, &body); err != nil {
		return web.Fail(fmt.Errorf("laratempl: render component: %w", err))
	}

	return web.HTML(body.String())
}
