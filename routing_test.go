package laratempl_test

import (
	"context"
	"fmt"
	"io"
	"testing"

	"github.com/a-h/templ"
	"github.com/f24aalam/laratempl"
	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/laraveltest"
	"go.laravel.com/routing"
	"go.laravel.com/urls"
	"go.laravel.com/web"
)

func TestRouteWithoutRenderContext(t *testing.T) {
	for _, ctx := range []context.Context{nil, t.Context()} {
		if link, err := laratempl.Route(ctx, "home"); link != "" || err == nil {
			t.Errorf("Route = %q, %v, want empty URL and error", link, err)
		}
		if laratempl.RouteIs(ctx, "*") {
			t.Error("RouteIs matched without a request")
		}
	}
}

func TestRouteUsesLaravelGenerator(t *testing.T) {
	client := laraveltest.New(t, laravel.Options{
		Env: config.NewEnv(map[string]string{"APP_URL": "https://configured.example", "OTEL_SDK_DISABLED": "true"}),
		Routes: laravel.Routes{API: func(router *routing.Router, _ *config.Config) {
			router.Get("/users/{id}/{tab?}", func(r *web.Request) *web.Response { return web.HTML("") }).Name("users.show")
			router.Get("/probe/{key}", func(r *web.Request) *web.Response {
				return laratempl.Render(r, templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
					key := r.PathValue("key")
					link, err := laratempl.Route(ctx, "users.show", urls.Params{"id": key + " /?#", "tag": []string{"a&b", "c d"}})
					if err != nil {
						return err
					}
					withTab, err := laratempl.Route(ctx, "users.show", "id", key, "tab", "posts")
					if err != nil {
						return err
					}
					for _, call := range []struct {
						name string
						args []any
					}{
						{"missing", nil}, {"users.show", nil}, {"users.show", []any{"id"}},
					} {
						if _, err := laratempl.Route(ctx, call.name, call.args...); err == nil {
							return fmt.Errorf("expected generation error for %s %v", call.name, call.args)
						}
					}
					_, err = fmt.Fprintf(w, "%s\n%s\n%t %t", link, withTab,
						laratempl.RouteIs(ctx, "missing", "probe.*"), laratempl.RouteIs(ctx, "users.show"))
					return err
				}))
			}).Name("probe.show")
		}},
	})
	for _, key := range []string{"42", "84"} {
		t.Run(key, func(t *testing.T) {
			t.Parallel()
			client.NewBrowser().Get("https://configured.example/api/probe/" + key).AssertOK().
				AssertSeeHTML("https://configured.example/api/users/" + key + "%20%2F%3F%23?tag%5B%5D=a%26b&tag%5B%5D=c+d").
				AssertSeeHTML("https://configured.example/api/users/" + key + "/posts").
				AssertSee("true false")
		})
	}
}
