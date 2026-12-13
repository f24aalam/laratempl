package laratempl

import (
	"context"

	"go.laravel.com/validation"
)

// Errors returns Laravel's flashed validation errors in field order. With no
// bag (or an empty bag name), it reads the default bag. A missing request,
// session, or bag returns nil.
func Errors(ctx context.Context, bag ...string) validation.Errors {
	r, ok := Request(ctx)
	if !ok || !r.HasSession() {
		return nil
	}
	name := ""
	if len(bag) > 0 {
		name = bag[0]
	}
	return r.Session().Errors(name)
}

// Error returns the first validation message for field, or an empty string.
func Error(ctx context.Context, field string, bag ...string) string {
	if messages := Errors(ctx, bag...).Messages(field); len(messages) > 0 {
		return messages[0]
	}
	return ""
}

// HasError reports whether the field has one or more validation messages.
func HasError(ctx context.Context, field string, bag ...string) bool {
	return len(Errors(ctx, bag...).Messages(field)) > 0
}
