package laratempl

import (
	"context"
	"errors"
	"strings"

	"go.laravel.com/auth"
)

// Authenticated reports whether Laravel's active request guard has an
// authenticated user. It returns false outside a request or without a guard.
func Authenticated(ctx context.Context) bool {
	authenticated, available := authentication(ctx)
	return available && authenticated
}

// Guest reports whether Laravel's active request guard represents a guest.
// It returns false outside a request or without a guard.
func Guest(ctx context.Context) bool {
	authenticated, available := authentication(ctx)
	return available && !authenticated
}

func authentication(ctx context.Context) (authenticated, available bool) {
	r, ok := Request(ctx)
	if !ok {
		return false, false
	}

	defer func() {
		if failure := recover(); failure != nil {
			if message, ok := failure.(string); !ok || !strings.HasPrefix(message, "auth: ctx has no authentication: ") {
				panic(failure)
			}
			authenticated, available = false, false
		}
	}()
	return auth.Check(r), true
}

// User returns Laravel's copy of the authenticated user for model type U.
// It returns nil, false for a guest, a missing request or guard, or a
// different guard model type. Pass the model type itself, such as User[UserModel].
func User[U any](ctx context.Context) (*U, bool) {
	user, err := requestUser[U](ctx)
	return user, err == nil && user != nil
}

func requestUser[U any](ctx context.Context) (user *U, err error) {
	r, ok := Request(ctx)
	if !ok {
		return nil, errors.New("laratempl: authentication requires a Laravel request")
	}

	// Laravel v0.4.0 has no checked guard or user accessor. Convert only the
	// documented guard lookup panics, leaving unexpected faults to Laravel.
	defer func() {
		if failure := recover(); failure != nil {
			message, ok := failure.(string)
			switch {
			case ok && strings.HasPrefix(message, "auth: ctx has no authentication for "):
				err = errors.New("laratempl: request has no authentication guard")
			case ok && strings.HasPrefix(message, "auth: this route's authentication logs in "):
				err = errors.New("laratempl: authentication guard has a different user type")
			default:
				panic(failure)
			}
		}
	}()
	return auth.User[U](r), nil
}
