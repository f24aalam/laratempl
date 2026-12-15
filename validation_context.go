package laratempl

import (
	"context"

	"go.laravel.com/session"
	"go.laravel.com/validation"
)

type inPlaceValidation struct {
	bag    string
	fields validation.Errors
}

type inPlaceValidationKey struct{}

func withInPlaceValidation(ctx context.Context, bag string, fields validation.Errors) context.Context {
	return context.WithValue(ctx, inPlaceValidationKey{}, inPlaceValidation{bag: bag, fields: fields})
}

func inPlaceValidationErrors(ctx context.Context, bag string) (validation.Errors, bool) {
	if ctx == nil {
		return nil, false
	}
	stored, ok := ctx.Value(inPlaceValidationKey{}).(inPlaceValidation)
	if !ok || stored.bag != bag {
		return nil, false
	}
	return stored.fields, true
}

func validationBag(ctx context.Context, bag ...string) string {
	if len(bag) > 0 && bag[0] != "" {
		return bag[0]
	}
	return session.DefaultBag
}
