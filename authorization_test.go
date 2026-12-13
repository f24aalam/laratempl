package laratempl

import (
	"context"
	"errors"
	"testing"

	"go.laravel.com/auth"
)

func TestAuthorization(t *testing.T) {
	type contextKey struct{}
	base := context.WithValue(t.Context(), contextKey{}, "value")
	signedIn := requestContext(auth.WithUser(base, &authTestUser{ID: "1"}))
	guest := requestContext(auth.WithUser[authTestUser](base, nil))
	failure := errors.New("policy failed")
	owner := func(id string) auth.Ability[authTestUser] {
		return func(ctx context.Context, u *authTestUser) error {
			if ctx.Value(contextKey{}) != "value" {
				return failure
			}
			return auth.Allow(u.ID == id)
		}
	}

	for _, tt := range []struct {
		name                    string
		ctx                     context.Context
		ability                 auth.Ability[authTestUser]
		allowed, denied, failed bool
	}{
		{"owner", signedIn, owner("1"), true, false, false},
		{"other user", signedIn, owner("2"), false, true, false},
		{"guest", guest, owner("1"), false, true, false},
		{"missing context", nil, owner("1"), false, false, true},
		{"missing guard", requestContext(base), owner("1"), false, false, true},
		{"wrong guard", requestContext(auth.WithUser(base, &struct{ authTestUser }{authTestUser{ID: "1"}})), owner("1"), false, false, true},
		{"nil ability", signedIn, nil, false, false, true},
		{"policy failure", signedIn, func(context.Context, *authTestUser) error { return failure }, false, false, true},
	} {
		t.Run(tt.name, func(t *testing.T) {
			allowed, err := Can(tt.ctx, tt.ability)
			if allowed != tt.allowed || (err != nil) != tt.failed {
				t.Fatalf("Can = %v, %v", allowed, err)
			}
			denied, err := Cannot(tt.ctx, tt.ability)
			if denied != tt.denied || (err != nil) != tt.failed {
				t.Fatalf("Cannot = %v, %v", denied, err)
			}
		})
	}

	public := auth.GuestAbility[authTestUser](func(_ context.Context, user *authTestUser) error {
		return auth.Allow(user == nil)
	})
	if allowed, err := Can(guest, public); !allowed || err != nil {
		t.Fatalf("guest ability = %v, %v", allowed, err)
	}
	ability := auth.Ability[authTestUser](func(context.Context, *authTestUser) error { return failure })
	if _, err := Can(signedIn, ability); !errors.Is(err, failure) {
		t.Fatalf("lost policy error: %v", err)
	}
}

func TestAuthorizationCancellationFailsClosed(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	ctx = requestContext(auth.WithUser(ctx, &authTestUser{ID: "1"}))
	allowed, err := Can(ctx, func(context.Context, *authTestUser) error {
		cancel()
		return nil
	})
	if allowed || !errors.Is(err, context.Canceled) {
		t.Fatalf("Can on canceled request = %v, %v", allowed, err)
	}
}
