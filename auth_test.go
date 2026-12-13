package laratempl

import (
	"context"
	"net/http/httptest"
	"testing"

	"go.laravel.com/auth"
	"go.laravel.com/web"
)

type authTestUser struct {
	ID string
}

func requestContext(ctx context.Context) context.Context {
	r := web.NewRequest(httptest.NewRequestWithContext(ctx, "GET", "/", nil))
	return context.WithValue(r.Context(), requestKey{}, r)
}

func TestAuthentication(t *testing.T) {
	for _, tt := range []struct {
		name                 string
		ctx                  context.Context
		authenticated, guest bool
	}{
		{"missing request", nil, false, false},
		{"missing guard", requestContext(t.Context()), false, false},
		{"typed nil guest", requestContext(auth.WithUser[authTestUser](t.Context(), nil)), false, true},
		{"authenticated", requestContext(auth.WithUser(t.Context(), &authTestUser{ID: "1"})), true, false},
	} {
		t.Run(tt.name, func(t *testing.T) {
			if Authenticated(tt.ctx) != tt.authenticated || Guest(tt.ctx) != tt.guest {
				t.Fatal("unexpected authentication status")
			}
			user, ok := User[authTestUser](tt.ctx)
			if ok != tt.authenticated || (user != nil) != ok {
				t.Fatalf("unexpected user result: %v, %v", user, ok)
			}
			if user, ok := User[struct{}](tt.ctx); user != nil || ok {
				t.Fatal("incompatible user type resolved")
			}
		})
	}
}

func TestAuthenticationIsRequestScoped(t *testing.T) {
	for _, id := range []string{"one", "two", ""} {
		t.Run("request-"+id, func(t *testing.T) {
			t.Parallel()
			ctx := t.Context()
			if id == "" {
				ctx = auth.WithUser[authTestUser](ctx, nil)
			} else {
				ctx = auth.WithUser(ctx, &authTestUser{ID: id})
			}
			ctx = requestContext(ctx)
			user, ok := User[authTestUser](ctx)
			if Authenticated(ctx) != (id != "") || Guest(ctx) != (id == "") ||
				ok != (id != "") || (ok && user.ID != id) {
				t.Fatalf("unexpected user or authentication status for %q", id)
			}
		})
	}
}

func (u authTestUser) AuthIdentifier() string  { return u.ID }
func (authTestUser) AuthPassword() string      { return "" }
func (authTestUser) AuthRememberToken() string { return "" }
