package laratempl_test

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/a-h/templ"
	"github.com/f24aalam/laratempl"
	"go.laravel.com/web"
)

func TestRequestReturnsTheOriginalRequestInNestedComponents(t *testing.T) {
	request := web.NewRequest(httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/nested", nil))
	child := templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
		got, ok := laratempl.Request(ctx)
		if !ok || got != request {
			t.Fatal("nested component did not receive the original Laravel request")
		}
		_, err := io.WriteString(w, got.URL.Path)
		return err
	})
	layout := templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
		return child.Render(templ.InitializeContext(ctx), w)
	})

	response := laratempl.Render(request, layout)
	if response.Status != http.StatusOK || string(response.Body) != "/nested" {
		t.Errorf("response = %d %q, want 200 /nested", response.Status, response.Body)
	}
	if got, ok := laratempl.Request(request.Context()); got != nil || ok {
		t.Error("render modified the original request context")
	}
}

func TestRequestOutsideRender(t *testing.T) {
	for _, ctx := range []context.Context{t.Context(), nil} {
		if got, ok := laratempl.Request(ctx); got != nil || ok {
			t.Error("Request should return nil, false outside a Laravel render")
		}
	}
}
