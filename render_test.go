package laratempl_test

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/a-h/templ"
	"github.com/f24aalam/laratempl"
	"go.laravel.com/web"
)

func TestRenderHTML(t *testing.T) {
	const markup = "<h1>Welcome</h1>"
	request := web.NewRequest(httptest.NewRequest(http.MethodGet, "/", nil))
	render := templ.ComponentFunc(func(_ context.Context, w io.Writer) error {
		_, err := io.WriteString(w, markup)
		return err
	})

	response := laratempl.Render(request, render)

	if response.Status != http.StatusOK || string(response.Body) != markup {
		t.Fatalf("response = %d %q, want 200 %q", response.Status, response.Body, markup)
	}
	if got := response.Header.Get("Content-Type"); got != "text/html; charset=utf-8" {
		t.Errorf("Content-Type = %q, want text/html; charset=utf-8", got)
	}
}

func TestRenderPreservesHTTPContext(t *testing.T) {
	type valueKey struct{}
	deadline := time.Now().Add(time.Hour)
	parent, stop := context.WithDeadline(context.WithValue(t.Context(), valueKey{}, "original"), deadline)
	defer stop()
	ctx, cancel := context.WithCancelCause(parent)
	defer cancel(nil)
	request := web.NewRequest(httptest.NewRequestWithContext(ctx, http.MethodGet, "/", nil))
	cause := errors.New("request canceled")

	response := laratempl.Render(request, templ.ComponentFunc(func(got context.Context, _ io.Writer) error {
		if got.Value(valueKey{}) != "original" {
			t.Error("component context did not inherit the request's value")
		}
		if inherited, ok := got.Deadline(); !ok || !inherited.Equal(deadline) {
			t.Errorf("component deadline = %v, %t, want %v", inherited, ok, deadline)
		}
		cancel(cause)
		if got.Err() != context.Canceled || context.Cause(got) != cause {
			t.Error("component context did not inherit request cancellation")
		}
		return got.Err()
	}))

	if !errors.Is(response.Cause(), context.Canceled) {
		t.Errorf("response cause = %v, want context.Canceled", response.Cause())
	}
}

func TestRenderEmptyOutput(t *testing.T) {
	request := web.NewRequest(httptest.NewRequest(http.MethodGet, "/", nil))
	component := templ.ComponentFunc(func(context.Context, io.Writer) error {
		return nil
	})

	response := laratempl.Render(request, component)

	if response.Status != http.StatusOK || len(response.Body) != 0 {
		t.Errorf("empty response = %d %q, want 200 with an empty body", response.Status, response.Body)
	}
	if got := response.Header.Get("Content-Type"); got != "text/html; charset=utf-8" {
		t.Errorf("empty response Content-Type = %q, want text/html; charset=utf-8", got)
	}
}

func TestRenderFailureDiscardsPartialOutput(t *testing.T) {
	cause := errors.New("component failed")
	request := web.NewRequest(httptest.NewRequest(http.MethodGet, "/", nil))
	component := templ.ComponentFunc(func(_ context.Context, w io.Writer) error {
		_, _ = io.WriteString(w, "<p>Partial output</p>")
		return cause
	})

	response := laratempl.Render(request, component)

	if response.Status != http.StatusInternalServerError || len(response.Body) != 0 {
		t.Fatalf("response = %d %q, want 500 with an empty body", response.Status, response.Body)
	}
	if !errors.Is(response.Cause(), cause) {
		t.Errorf("response cause = %v, want %v", response.Cause(), cause)
	}
}

func TestRenderNilComponent(t *testing.T) {
	request := web.NewRequest(httptest.NewRequest(http.MethodGet, "/", nil))
	response := laratempl.Render(request, nil)

	if response.Status != http.StatusInternalServerError || response.Cause() == nil || len(response.Body) != 0 {
		t.Errorf("response = %d %q with cause %v, want a 500 error with an empty body", response.Status, response.Body, response.Cause())
	}
}

func TestConcurrentRequestsRenderIndependently(t *testing.T) {
	component := templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
		r, ok := laratempl.Request(ctx)
		if !ok {
			return errors.New("missing request")
		}
		_, err := io.WriteString(w, r.URL.Path)
		return err
	})

	for i := range 32 {
		name := fmt.Sprintf("request-%d", i)
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			want := "/" + name
			request := web.NewRequest(httptest.NewRequestWithContext(t.Context(), http.MethodGet, want, nil))
			response := laratempl.Render(request, component)

			if response.Status != http.StatusOK || string(response.Body) != want {
				t.Errorf("response = %d %q, want 200 %q", response.Status, response.Body, want)
			}
		})
	}
}
