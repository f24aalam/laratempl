package laratempl

import (
	"context"
	"errors"
	"io"
	"net/http"
	"strings"

	"github.com/a-h/templ"
)

// Method renders Laravel's hidden _method field for a POST form.
// It accepts PUT, PATCH, and DELETE case-insensitively. Other methods
// return a render error without writing a field.
func Method(method string) templ.Component {
	method = strings.ToUpper(method)
	return templ.ComponentFunc(func(_ context.Context, w io.Writer) error {
		switch method {
		case http.MethodPut, http.MethodPatch, http.MethodDelete:
			_, err := io.WriteString(w, `<input type="hidden" name="_method" value="`+templ.EscapeString(method)+`">`)
			return err
		default:
			return errors.New("laratempl: method override requires PUT, PATCH, or DELETE")
		}
	})
}
