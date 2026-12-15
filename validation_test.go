package laratempl_test

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/a-h/templ"
	"github.com/f24aalam/laratempl"
	"go.laravel.com/session"
	"go.laravel.com/validation"
	"go.laravel.com/web"
)

func withRenderContext(t *testing.T, s *session.Session, inspect func(context.Context)) {
	t.Helper()
	request := web.NewRequest(httptest.NewRequestWithContext(t.Context(), "GET", "/", nil))
	if s != nil {
		request.SetSession(s)
	}
	laratempl.Render(request, templ.ComponentFunc(func(ctx context.Context, _ io.Writer) error {
		inspect(ctx)
		return nil
	}))
}

func TestValidationReadsInPlaceErrorsWithoutSessionFlash(t *testing.T) {
	request := web.NewRequest(httptest.NewRequestWithContext(t.Context(), "POST", "/demo", nil))
	fields := validation.Errors{{Field: "email", Messages: []string{"Invalid email."}}}
	response := laratempl.RenderWithErrors(request, templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
		if !laratempl.HasError(ctx, "email") || laratempl.Error(ctx, "email") != "Invalid email." {
			t.Error("in-place validation errors were not available during render")
		}
		return nil
	}), &web.InputError{Fields: fields})
	if response.Status != http.StatusUnprocessableEntity {
		t.Fatalf("status = %d, want 422", response.Status)
	}
}

func TestValidationReadsNativeBags(t *testing.T) {
	s := session.New("", nil)
	var fields validation.Errors
	fields.Add("user.email", "First")
	fields.Add("user.email", "Second")
	fields.Add("name", "Required")
	s.FlashErrors("", fields)
	s.FlashErrors("profile", validation.Errors{{Field: "user.email", Messages: []string{"Profile"}}})

	withRenderContext(t, s, func(ctx context.Context) {
		if got := laratempl.Errors(ctx); len(got) != 2 || len(got.Messages("user.email")) != 2 || got[0].Field != "user.email" {
			t.Fatalf("unexpected validation errors: %#v", got)
		}
		if !laratempl.HasError(ctx, "user.email") || laratempl.Error(ctx, "user.email") != "First" {
			t.Error("default bag did not return the first nested field error")
		}
		if !laratempl.HasError(ctx, "user.email", "profile") || laratempl.Error(ctx, "user.email", "profile") != "Profile" {
			t.Error("named bag did not return its field error")
		}
		if laratempl.Error(ctx, "missing") != "" || laratempl.HasError(ctx, "missing") || laratempl.Errors(ctx, "missing") != nil {
			t.Error("missing validation data was not empty")
		}
	})
}

func TestFormHelpersWithoutValidationState(t *testing.T) {
	check := func(ctx context.Context) {
		if laratempl.Errors(ctx) != nil || laratempl.HasError(ctx, "email") || laratempl.Error(ctx, "email") != "" {
			t.Error("validation helpers returned data without validation state")
		}
		if got := laratempl.Old(ctx, "email", "fallback"); got != "fallback" {
			t.Errorf("Old = %q, want fallback", got)
		}
	}
	check(nil)
	check(t.Context())
	withRenderContext(t, nil, check)
	withRenderContext(t, session.New("", nil), check)
}

func TestOldReadsScalarInputAndFiltersSensitiveFields(t *testing.T) {
	s := session.New("", nil)
	s.FlashInput(map[string]any{
		"user":  map[string]any{"email": "<form>", "password": "secret", "access_token": "secret"},
		"blank": "", "null": nil, "count": 42, "subscribe": false, "options": []string{"one"},
	})
	withRenderContext(t, s, func(ctx context.Context) {
		for field, want := range map[string]string{
			"user.email": "<form>", "blank": "", "null": "", "count": "42", "subscribe": "false",
			"options": "", "user": "", "user.password": "", "user.access_token": "", "missing": "fallback",
		} {
			if got := laratempl.Old(ctx, field, "fallback"); got != want {
				t.Errorf("Old(%q) = %q, want %q", field, got, want)
			}
		}
		if laratempl.Old(ctx, "missing") != "" {
			t.Error("missing field without fallback was not empty")
		}
	})
}
