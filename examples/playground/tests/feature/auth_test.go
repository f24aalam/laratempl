package feature_test

import (
	"context"
	"errors"
	"strconv"
	"sync/atomic"
	"testing"

	"app/authdemo"
	"app/resources/views"
	"app/tests"

	"github.com/f24aalam/laratempl"
	laravel "go.laravel.com"
	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/laraveltest"
	"go.laravel.com/routing"
	"go.laravel.com/web"
)

func TestAuthDemoWithNativeAuthentication(t *testing.T) {
	client := tests.New(t)
	client.Get("/auth-demo").AssertOK().
		AssertSee("You are browsing as a guest.").
		AssertDontSee("Signed in as").
		AssertDontSee("Open owner preview")
	client.Get("/auth-demo/preview").AssertUnauthorized()

	owner := authdemo.User{ID: authdemo.PreviewOwner, Name: "<em>Ada & Grace</em>"}
	ownerBrowser := client.NewBrowser().ActingAs(&owner)
	ownerBrowser.Get("/auth-demo").AssertOK().
		AssertSee("Your account").
		AssertSeeHTML("<p>Signed in as &lt;em&gt;Ada &amp; Grace&lt;/em&gt;</p>").
		AssertDontSeeHTML(owner.Name).
		AssertDontSee("You are browsing as a guest.").
		AssertSee("Open owner preview")
	ownerBrowser.Get("/auth-demo/preview").AssertOK().AssertSee("Owner-only preview")

	visitor := authdemo.User{ID: 2, Name: "Visitor"}
	visitorBrowser := client.NewBrowser().ActingAs(&visitor)
	visitorBrowser.Get("/auth-demo").AssertOK().
		AssertSee("Signed in as Visitor").
		AssertDontSee("You are browsing as a guest.").
		AssertDontSee("Open owner preview")
	visitorBrowser.Get("/auth-demo/preview").AssertForbidden()
}

type demoUsers struct {
	auth.ModelUsers[authdemo.User]
	byID    map[string]authdemo.User
	lookups atomic.Int32
	failure error
}

func (p *demoUsers) Find(_ context.Context, id string) (*authdemo.User, error) {
	p.lookups.Add(1)
	if id == "3" {
		return nil, p.failure
	}
	user, ok := p.byID[id]
	if !ok {
		return nil, nil
	}
	return &user, nil
}

func TestAuthDemoSessionIsolationAndProviderFailure(t *testing.T) {
	owner := authdemo.User{ID: authdemo.PreviewOwner, Name: "Session Owner"}
	visitor := authdemo.User{ID: 2, Name: "Session Visitor"}
	unavailable := authdemo.User{ID: 3, Name: "Unavailable User"}
	provider := &demoUsers{
		byID:    map[string]authdemo.User{strconv.Itoa(owner.ID): owner, strconv.Itoa(visitor.ID): visitor},
		failure: errors.New("user provider unavailable"),
	}
	client := tests.New(t, laraveltest.OptionFunc(func(_ testing.TB, options *laravel.Options) {
		options.Users = []laravel.UserProvider{laravel.Users[authdemo.User](provider)}
		webRoutes := options.Routes.Web
		options.Routes.Web = func(route *routing.Router, cfg *config.Config) {
			webRoutes(route, cfg)
			// This route exists only in this test application. ActingAs
			// supplies the identity and Laravel writes the real session.
			route.Middleware(auth.Authenticate{}).Post("/test-session", func(r *web.Request) *web.Response {
				if err := auth.Login(r, r.User[authdemo.User](), false); err != nil {
					return web.Fail(err)
				}
				return web.HTML("Session established")
			})
		}
	}))
	first, second, guest, broken := client.NewBrowser(), client.NewBrowser(), client.NewBrowser(), client.NewBrowser()
	first.ActingAs(&owner).Post("/test-session", nil).AssertOK().AssertAuthenticatedAs(&owner)
	second.ActingAs(&visitor).Post("/test-session", nil).AssertOK().AssertAuthenticatedAs(&visitor)
	broken.ActingAs(&unavailable).Post("/test-session", nil).AssertOK().AssertAuthenticatedAs(&unavailable)

	before := provider.lookups.Load()
	first.Get("/auth-demo").AssertOK().AssertSee("Signed in as Session Owner").AssertSee("Open owner preview")
	if got := provider.lookups.Load() - before; got != 1 {
		t.Fatalf("provider lookups during one render = %d, want 1", got)
	}
	broken.Get("/auth-demo").AssertInternalServerError().
		AssertDontSee("Open owner preview").AssertDontSee(provider.failure.Error()).
		AssertReported(provider.failure)

	t.Run("concurrent browsers", func(t *testing.T) {
		t.Run("owner", func(t *testing.T) {
			t.Parallel()
			first.Get("/auth-demo").AssertOK().AssertSee("Signed in as Session Owner").
				AssertDontSee("Session Visitor").AssertSee("Open owner preview")
			first.Get("/auth-demo/preview").AssertOK()
		})
		t.Run("visitor", func(t *testing.T) {
			t.Parallel()
			second.Get("/auth-demo").AssertOK().AssertSee("Signed in as Session Visitor").
				AssertDontSee("Session Owner").AssertDontSee("Open owner preview")
			second.Get("/auth-demo/preview").AssertForbidden()
		})
		t.Run("guest", func(t *testing.T) {
			t.Parallel()
			guest.Get("/auth-demo").AssertOK().AssertSee("You are browsing as a guest.").
				AssertDontSee("Signed in as").AssertDontSee("Open owner preview")
			guest.Get("/auth-demo/preview").AssertUnauthorized()
		})
	})
}

func TestAuthDemoPolicyFailurePropagatesThroughRender(t *testing.T) {
	failure := errors.New("policy service unavailable")
	client := tests.New(t, laraveltest.OptionFunc(func(_ testing.TB, options *laravel.Options) {
		webRoutes := options.Routes.Web
		options.Routes.Web = func(route *routing.Router, cfg *config.Config) {
			webRoutes(route, cfg)
			route.Get("/test-policy-error", func(r *web.Request) *web.Response {
				return laratempl.Render(r, views.AuthDemo(func(context.Context, *authdemo.User) error {
					return failure
				}))
			})
		}
	}))

	client.ActingAs(&authdemo.User{ID: authdemo.PreviewOwner, Name: "Private Name"}).
		Get("/test-policy-error").AssertInternalServerError().
		AssertDontSee("Open owner preview").AssertDontSee("Private Name").
		AssertDontSee(failure.Error()).AssertReported(failure)
}

func TestAuthDemoUsesNativeRequestGuard(t *testing.T) {
	failure := errors.New("request guard unavailable")
	client := tests.New(t, laraveltest.OptionFunc(func(_ testing.TB, options *laravel.Options) {
		webRoutes := options.Routes.Web
		options.Routes.Web = func(route *routing.Router, cfg *config.Config) {
			webRoutes(route, cfg)
			show := func(r *web.Request) *web.Response {
				return laratempl.Render(r, views.AuthDemo(authdemo.ViewOwnerPreview(authdemo.PreviewOwner)))
			}
			route.Middleware(auth.Via(func(r *web.Request) (*authdemo.User, error) {
				switch r.URL.Path {
				case "/test-guard/member":
					return &authdemo.User{ID: 2, Name: "Request Guard User"}, nil
				case "/test-guard/failure":
					return nil, failure
				default:
					return nil, nil
				}
			})).Get("/test-guard/{case}", show)
		}
	}))
	client.Get("/test-guard/member").AssertOK().
		AssertSee("Signed in as Request Guard User").AssertDontSee("Open owner preview")
	client.Get("/test-guard/guest").AssertUnauthorized()
	client.Get("/test-guard/failure").AssertInternalServerError().
		AssertDontSee("Open owner preview").AssertReported(failure)
}
