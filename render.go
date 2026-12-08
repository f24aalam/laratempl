package templ

import (
	"bytes"
	"errors"
	"fmt"

	gotempl "github.com/a-h/templ"
	"go.laravel.com/web"
)

// Render renders component using the HTTP request's context and returns an HTML
// response. If rendering fails or component is nil, Laravel handles the error.
func Render(r *web.Request, component gotempl.Component) *web.Response {
	if component == nil {
		return web.Fail(errors.New("templ: nil component"))
	}

	var body bytes.Buffer
	if err := component.Render(r.Context(), &body); err != nil {
		return web.Fail(fmt.Errorf("templ: render component: %w", err))
	}

	return web.HTML(body.String())
}
