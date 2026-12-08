package laraveltempl

import (
	"bytes"
	"errors"
	"fmt"

	"github.com/a-h/templ"
	"go.laravel.com/web"
)

// Render renders component using the HTTP request's context and returns an HTML
// response. If rendering fails or component is nil, Laravel handles the error.
func Render(r *web.Request, component templ.Component) *web.Response {
	if component == nil {
		return web.Fail(errors.New("laraveltempl: nil component"))
	}

	var body bytes.Buffer
	if err := component.Render(r.Context(), &body); err != nil {
		return web.Fail(fmt.Errorf("laraveltempl: render component: %w", err))
	}

	return web.HTML(body.String())
}
