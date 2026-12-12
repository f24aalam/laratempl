package laratempl_test

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/a-h/templ"
	"github.com/f24aalam/laratempl"
	"go.laravel.com/session"
	"go.laravel.com/web"
)

func TestCSRFUsesAndEscapesTheCurrentSessionToken(t *testing.T) {
	field := laratempl.CSRF()
	layout := templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
		return field.Render(templ.InitializeContext(ctx), w)
	})

	for _, tc := range []struct {
		name    string
		payload string
		want    string
	}{
		{"first session", `{"token":"first-token"}`, "first-token"},
		{"second session", `{"token":"&<>\"'"}`, "&amp;&lt;&gt;&#34;&#39;"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			r := web.NewRequest(httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/", nil))
			r.SetSession(session.New("", []byte(tc.payload)))

			response := laratempl.Render(r, layout)
			want := `<input type="hidden" name="_token" value="` + tc.want + `" autocomplete="off">`
			if response.Status != http.StatusOK || string(response.Body) != want {
				t.Errorf("CSRF field differs from the escaped session token (status %d)", response.Status)
			}
		})
	}
}

func TestCSRFFailsWithoutRequestSessionOrToken(t *testing.T) {
	field := laratempl.CSRF()
	var body strings.Builder
	if err := field.Render(t.Context(), &body); err == nil || body.Len() != 0 {
		t.Error("CSRF should return a render error and write nothing without a request")
	}

	r := web.NewRequest(httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/", nil))
	response := laratempl.Render(r, field)
	if response.Status != http.StatusInternalServerError || response.Cause() == nil || len(response.Body) != 0 {
		t.Error("CSRF should fail the render without an attached session")
	}

	r.SetSession(&session.Session{})
	response = laratempl.Render(r, field)
	if response.Status != http.StatusInternalServerError || response.Cause() == nil || len(response.Body) != 0 {
		t.Error("CSRF should fail the render when the attached session has no token")
	}
}
