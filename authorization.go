package laratempl

import (
	"context"
	"errors"

	"go.laravel.com/auth"
)

// Can evaluates a Laravel ability for the current request's user. Pass policy
// arguments to the policy constructor before calling Can. Native denials
// return false, nil. Invalid calls and evaluation failures return false and
// an error.
func Can[U any, A ~func(context.Context, *U) error](ctx context.Context, ability A) (bool, error) {
	if ability == nil {
		return false, errors.New("laratempl: nil authorization ability")
	}
	user, err := requestUser[U](ctx)
	if err != nil {
		return false, err
	}
	if err := ctx.Err(); err != nil {
		return false, err
	}
	allowed, err := auth.Allows(ctx, user, ability)
	if err != nil {
		return false, err
	}
	if err := ctx.Err(); err != nil {
		return false, err
	}
	return allowed, nil
}

// Cannot reports a normal Laravel denial. Evaluation failures return false
// and an error, as in Can.
func Cannot[U any, A ~func(context.Context, *U) error](ctx context.Context, ability A) (bool, error) {
	allowed, err := Can(ctx, ability)
	return err == nil && !allowed, err
}
