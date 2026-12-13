package feature_test

import (
	"html"
	"net/http"
	"net/url"
	"regexp"
	"testing"

	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/laraveltest"
	"go.laravel.com/routing"
	"go.laravel.com/web"
	"go.laravel.com/webtest"

	"app/tests"
)

func TestContactFormRendersWithRequestAndNativeFields(t *testing.T) {
	page := tests.New(t).Get("/contact").AssertOK().
		AssertHeader("Content-Type", "text/html; charset=utf-8").
		AssertSeeHTML("<title>Contact | LaraTempl</title>").
		AssertSeeHTML("<p>Request path: /contact</p>").
		AssertSeeHTML(`<form method="POST" action="http://example.com/contact">`).
		AssertSeeHTML(`<input type="text" name="name">`).
		AssertSeeHTML(`<input type="email" name="email">`).
		AssertSeeHTML(`<textarea name="message"></textarea>`).
		AssertSeeHTML(`<input type="hidden" name="_method" value="PUT">`)

	contactToken(t, page)
}

func TestContactSubmissionsUseNativeCSRFAndMethodSpoofing(t *testing.T) {
	browser := tests.New(t)
	otherBrowser := browser.NewBrowser()
	token := contactToken(t, browser.Get("/contact").AssertOK())
	otherToken := contactToken(t, otherBrowser.Get("/contact").AssertOK())
	if otherToken == token {
		t.Fatal("independent browser sessions received the same token")
	}

	sameOrigin := browser.WithHeader("Sec-Fetch-Site", "same-origin")
	sameOrigin.Post("/contact", validMessage()).
		AssertRedirectToRoute("contact.index").AssertOK().AssertSee("Message submitted.")

	// Clear the test client's default same-origin header to exercise token validation.
	legacy := browser.WithHeader("Sec-Fetch-Site", "")
	legacy.Post("/contact", url.Values{
		"_token": {token}, "name": {"Ada"}, "email": {"ada@example.com"}, "message": {"Hello"},
	}).AssertRedirectToRoute("contact.index").AssertOK().AssertSee("Message submitted.")
	legacy.Post("/contact", url.Values{"_method": {"PUT"}, "_token": {token}, "message": {"Updated"}}).
		AssertOK().AssertSee("Message updated.")

	legacy.Post("/contact", nil).AssertForbidden().AssertHeader("X-CSRF-Error", "token-mismatch").AssertDontSee("Message submitted.")
	legacy.Post("/contact", url.Values{"_token": {"invalid"}}).AssertForbidden()
	legacy.Post("/contact", url.Values{"_method": {"PUT"}}).
		AssertForbidden().AssertDontSee("Message updated.")
	otherBrowser.WithHeader("Sec-Fetch-Site", "").Post("/contact", url.Values{"_token": {token}}).
		AssertForbidden()

	crossSite := browser.WithHeader("Sec-Fetch-Site", "cross-site").
		WithHeader("Origin", "https://other.example")
	crossSite.Post("/contact", nil).AssertForbidden()
	// A valid session token still passes when Fetch Metadata does not match.
	crossSite.Post("/contact", withToken(validMessage(), token)).
		AssertRedirectToRoute("contact.index").AssertOK().AssertSee("Message submitted.")
}

var csrfFieldPattern = regexp.MustCompile(`<input type="hidden" name="_token" value="([^"]+)" autocomplete="off">`)

func contactToken(t *testing.T, page *webtest.Response) string {
	t.Helper()
	fields := csrfFieldPattern.FindAllStringSubmatch(page.Body, -1)
	if len(fields) != 2 {
		t.Fatalf("found %d CSRF fields, want one per contact form", len(fields))
	}
	if page.Request == nil || !page.Request.HasSession() {
		t.Fatal("contact page was rendered without a Laravel session")
	}
	token := page.Request.Session().Token()
	for _, field := range fields {
		if html.UnescapeString(field[1]) != token {
			t.Fatal("the contact form's CSRF field does not match the session token")
		}
	}
	return html.UnescapeString(fields[0][1])
}

func validMessage() url.Values {
	return url.Values{"name": {"Ada"}, "email": {"ada@example.com"}, "message": {"Hello"}}
}

func withToken(values url.Values, token string) url.Values {
	values.Set("_token", token)
	return values
}

func TestInvalidContactSubmissionFlashesErrorsAndOldInput(t *testing.T) {
	browser := tests.New(t)
	other := browser.NewBrowser()
	token := contactToken(t, browser.Get("/contact").AssertOK())
	browser.From("/contact").WithoutRedirects().Post("/contact", url.Values{
		"_token": {token}, "name": {`<script>alert("name")</script>`},
		"email": {"invalid"}, "message": {"<b>"},
		"password": {"private-password"}, "access_token": {"private-token"},
	}).AssertRedirectBackWithErrors("email", "message").
		AssertSessionHasInput("email", "invalid").
		AssertSessionMissingInput("password").AssertSessionMissingInput("access_token").
		AssertSessionMissingInput("_token")

	other.Get("/contact").AssertOK().AssertDontSeeHTML(`class="error"`).AssertDontSee("invalid")
	page := browser.Get("/contact").AssertOK().
		AssertSeeHTML(`value="&lt;script&gt;alert(&#34;name&#34;)&lt;/script&gt;"`).
		AssertSeeHTML(`value="invalid"`).
		AssertSeeHTML(`<textarea name="message">&lt;b&gt;</textarea>`).
		AssertSeeHTML(`class="error" data-field="email"`).
		AssertSeeHTML(`class="error" data-field="message"`).
		AssertDontSeeHTML(`class="error" data-field="name"`).
		AssertDontSeeHTML(`<script>alert("name")</script>`).
		AssertDontSee("private-password").AssertDontSee("private-token")
	contactToken(t, page)

	browser.Get("/contact").AssertOK().AssertDontSeeHTML(`class="error"`).AssertDontSee("invalid")
}

func TestContactSuccessUsesNativeFlashAndRedirect(t *testing.T) {
	browser := tests.New(t)
	other := browser.NewBrowser()
	token := contactToken(t, browser.Get("/contact").AssertOK())

	browser.WithoutRedirects().Post("/contact", withToken(validMessage(), token)).
		AssertStatus(http.StatusSeeOther).AssertRedirectToRoute("contact.index").
		AssertSessionHas("status", "Message submitted.")

	other.Get("/contact").AssertOK().AssertDontSee("Message submitted.")
	browser.Get("/contact").AssertOK().AssertSeeHTML(`<p role="status">Message submitted.</p>`)
	browser.Get("/contact").AssertOK().AssertDontSee("Message submitted.")
}

func TestContactEscapesNativeFlashedMessages(t *testing.T) {
	const message = "<script>alert(1)</script>"
	browser := tests.New(t, laraveltest.OptionFunc(func(_ testing.TB, options *laravel.Options) {
		webRoutes := options.Routes.Web
		options.Routes.Web = func(router *routing.Router, cfg *config.Config) {
			webRoutes(router, cfg)
			router.Post("/test-messages", func(_ *web.Request) *web.Response {
				return web.RedirectRoute("contact.index").With("status", message).WithError("email", message)
			})
		}
	}))
	browser.Post("/test-messages", nil).AssertRedirectToRoute("contact.index").AssertOK().
		AssertSeeHTML(`<p role="status">&lt;script&gt;alert(1)&lt;/script&gt;</p>`).
		AssertSeeHTML(`<p class="error" data-field="email">&lt;script&gt;alert(1)&lt;/script&gt;</p>`).
		AssertDontSeeHTML(message)
}
