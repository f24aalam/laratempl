package laratempl

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"net/http"

	"github.com/a-h/templ"
	"go.laravel.com/session"
	"go.laravel.com/web"
)

// Render renders component in a context derived from r and returns an HTML
// response. Components can retrieve r with Request. If rendering fails or
// component is nil, Laravel handles the error.
func Render(r *web.Request, component templ.Component) *web.Response {
	return render(r, component, nil)
}

// RenderWithErrors renders component with validation errors attached for the
// current response. Use it when re-rendering a form fragment for HTMX without
// redirecting, so Error, HasError, and Errors read invalid during the render.
func RenderWithErrors(r *web.Request, component templ.Component, invalid *web.InputError) *web.Response {
	if invalid == nil {
		return Render(r, component)
	}
	return render(r, component, invalid).WithStatus(http.StatusUnprocessableEntity)
}

func render(r *web.Request, component templ.Component, invalid *web.InputError) *web.Response {
	if component == nil {
		return web.Fail(errors.New("laratempl: nil component"))
	}

	var body bytes.Buffer
	ctx := context.WithValue(r.Context(), requestKey{}, r)
	if invalid != nil {
		bag := invalid.Bag
		if bag == "" {
			bag = session.DefaultBag
		}
		ctx = withInPlaceValidation(ctx, bag, invalid.Fields)
	}
	if err := component.Render(ctx, &body); err != nil {
		return web.Fail(fmt.Errorf("laratempl: render component: %w", err))
	}

	return web.HTML(body.String())
}
