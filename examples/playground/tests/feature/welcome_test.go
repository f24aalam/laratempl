package feature_test

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/url"
	"testing"

	"github.com/a-h/templ"
	"github.com/f24aalam/laratempl"
	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/laraveltest"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/resources/views"
	"app/tests"
)

func TestTheWelcomePageRenders(t *testing.T) {
	client := tests.New(t)

	client.Get("/").AssertOK().
		AssertHeader("Content-Type", "text/html; charset=utf-8").
		AssertSeeHTML(`<html lang="en">`).
		AssertSeeHTML("<title>LaraTempl</title>").
		AssertSeeHTML("<h1>LaraTempl</h1>").
		AssertSeeHTML("<li>Typed components</li>").
		AssertSeeHTML("<li>Reusable layouts</li>").
		AssertSeeHTML("<li>Automatic HTML escaping</li>").
		AssertSeeHTML(`<a href="/native">Open the native view</a>`)
}

func TestTheHelloPageRendersAndEscapesTheRouteParameter(t *testing.T) {
	client := tests.New(t)

	client.Get("/hello/Ada").AssertOK().
		AssertSeeHTML("<h1>Hello, Ada!</h1>").
		AssertDontSeeHTML("<ul>")

	name := "<em>Ada & Grace</em>"
	client.Get("/hello/" + url.PathEscape(name)).AssertOK().
		AssertSeeHTML("<h1>Hello, &lt;em&gt;Ada &amp; Grace&lt;/em&gt;!</h1>").
		AssertDontSeeHTML(name)
}

func TestTheNativeViewStillRenders(t *testing.T) {
	client := tests.New(t)

	client.Get("/native").AssertOK().
		AssertHeader("Content-Type", "text/html; charset=utf-8").
		AssertSeeHTML("<h1>Laravel Go native view</h1>")
}

func TestTemplResponsesUseLaravelsResponseLifecycle(t *testing.T) {
	failure := errors.New("component failed")
	client := tests.New(t, laraveltest.OptionFunc(func(_ testing.TB, options *laravel.Options) {
		webRoutes := options.Routes.Web
		options.Routes.Web = func(route *routing.Router, cfg *config.Config) {
			webRoutes(route, cfg)
			route.Get("/test-response", func(r *web.Request) *web.Response {
				return laratempl.Render(r, views.Welcome("Taylor", nil)).
					WithStatus(http.StatusAccepted).
					WithHeader("X-Renderer", "templ")
			})
			route.Get("/test-render-failure", func(r *web.Request) *web.Response {
				component := templ.ComponentFunc(func(_ context.Context, w io.Writer) error {
					_, _ = io.WriteString(w, "<p>Partial component output</p>")
					return failure
				})
				return laratempl.Render(r, component)
			})
		}
	}))

	client.Get("/test-response").AssertStatus(http.StatusAccepted).
		AssertHeader("X-Renderer", "templ").
		AssertSeeHTML("<h1>Hello, Taylor!</h1>")

	client.Get("/test-render-failure").AssertInternalServerError().
		AssertSee("Server Error").
		AssertDontSeeHTML("<p>Partial component output</p>").
		AssertDontSee(failure.Error())
	client.AssertReported(failure)
}

func TestNavigationUsesNamedURLsAndCurrentRoute(t *testing.T) {
	client := tests.New(t)
	client.Get("/").AssertOK().
		AssertSeeHTML(`href="http://example.com" class="active" aria-current="page">Home</a>`).
		AssertDontSeeHTML(`aria-current="page">Contact</a>`)
	client.Get("/contact").AssertOK().
		AssertSeeHTML(`href="http://example.com/contact" class="active" aria-current="page">Contact</a>`).
		AssertDontSeeHTML(`aria-current="page">Home</a>`)
}
