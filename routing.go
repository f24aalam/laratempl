package laratempl

import (
	"context"
	"fmt"
	"net/url"

	"github.com/a-h/templ"
	"go.laravel.com/urls"
)

// Route generates a named HTTP(S) URL using the current Laravel application's
// generator. Pass alternating names and values or one urls.Params map.
// Missing render context, invalid parameters and unknown routes return errors.
// As with urls.Route, the Laravel request must belong to a booted application.
func Route(ctx context.Context, name string, params ...any) (templ.SafeURL, error) {
	r, ok := Request(ctx)
	if !ok {
		return "", fmt.Errorf("laratempl: route %q requires a Laravel request", name)
	}
	link, err := urls.Route(r, name, params...)
	if err != nil {
		return "", err
	}
	parsed, err := url.Parse(link)
	if err != nil || parsed.Hostname() == "" || parsed.User != nil ||
		(parsed.Scheme != "http" && parsed.Scheme != "https") {
		return "", fmt.Errorf("laratempl: route %q generated an invalid HTTP(S) URL", name)
	}
	safe := templ.URL(link)
	if safe == templ.FailedSanitizationURL {
		return "", fmt.Errorf("laratempl: route %q failed templ URL sanitization", name)
	}
	return safe, nil
}

// RouteIs reports whether the current named route matches any of Laravel's
// patterns, where * matches any sequence. It returns false outside a render.
func RouteIs(ctx context.Context, patterns ...string) bool {
	r, ok := Request(ctx)
	return ok && r.RouteIs(patterns...)
}
