package laratempl_test

import (
	"net/http"
	"strings"
	"testing"

	"github.com/f24aalam/laratempl"
)

func TestMethodRendersSupportedMethods(t *testing.T) {
	for _, tc := range []struct{ input, want string }{
		{http.MethodPut, "PUT"},
		{"patch", "PATCH"},
		{"Delete", "DELETE"},
	} {
		t.Run(tc.input, func(t *testing.T) {
			var body strings.Builder
			if err := laratempl.Method(tc.input).Render(t.Context(), &body); err != nil {
				t.Fatal(err)
			}
			want := `<input type="hidden" name="_method" value="` + tc.want + `">`
			if body.String() != want {
				t.Errorf("method field = %q, want %q", body.String(), want)
			}
		})
	}
}

func TestMethodRejectsInvalidOrUnsafeValues(t *testing.T) {
	for _, method := range []string{"", http.MethodGet, http.MethodPost, " PUT ", `PUT" autofocus="`} {
		var body strings.Builder
		if err := laratempl.Method(method).Render(t.Context(), &body); err == nil || body.Len() != 0 {
			t.Errorf("method %q should return a render error and write nothing", method)
		}
	}
}
