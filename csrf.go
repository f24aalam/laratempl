package laratempl

import (
	"context"
	"errors"
	"io"

	"github.com/a-h/templ"
)

// CSRF renders Laravel's hidden _token form field from the request's session.
// Rendering returns an error if the request, session, or token is unavailable.
func CSRF() templ.Component {
	return templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
		r, ok := Request(ctx)
		if !ok {
			return errors.New("laratempl: CSRF requires a Laravel request")
		}
		if !r.HasSession() {
			return errors.New("laratempl: CSRF requires a Laravel session")
		}
		token := r.Session().Token()
		if token == "" {
			return errors.New("laratempl: Laravel session has no CSRF token")
		}

		_, err := io.WriteString(w, `<input type="hidden" name="_token" value="`+templ.EscapeString(token)+`" autocomplete="off">`)
		return err
	})
}
