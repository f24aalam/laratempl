package feature_test

import (
	"html"
	"net/url"
	"regexp"
	"testing"

	"go.laravel.com/webtest"

	"app/tests"
)

func TestContactFormRendersWithRequestAndNativeFields(t *testing.T) {
	page := tests.New(t).Get("/contact").AssertOK().
		AssertHeader("Content-Type", "text/html; charset=utf-8").
		AssertSeeHTML("<title>Contact | LaraTempl</title>").
		AssertSeeHTML("<p>Request path: /contact</p>").
		AssertSeeHTML(`<form method="POST" action="/contact">`).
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
	sameOrigin.Post("/contact", url.Values{"message": {"Hello"}}).
		AssertOK().AssertSee("Message submitted.")

	// Clear the test client's default same-origin header to exercise token validation.
	legacy := browser.WithHeader("Sec-Fetch-Site", "")
	legacy.Post("/contact", url.Values{
		"_token": {token}, "name": {"Ada"}, "email": {"ada@example.com"}, "message": {"Hello"},
	}).AssertOK().AssertSee("Message submitted.")
	legacy.Post("/contact", url.Values{"_method": {"PUT"}, "_token": {token}, "message": {"Updated"}}).
		AssertOK().AssertSee("Message updated.")

	legacy.Post("/contact", nil).AssertStatus(419).AssertDontSee("Message submitted.")
	legacy.Post("/contact", url.Values{"_token": {"invalid"}}).AssertStatus(419)
	legacy.Post("/contact", url.Values{"_method": {"PUT"}}).
		AssertStatus(419).AssertDontSee("Message updated.")
	otherBrowser.WithHeader("Sec-Fetch-Site", "").Post("/contact", url.Values{"_token": {token}}).
		AssertStatus(419)

	crossSite := browser.WithHeader("Sec-Fetch-Site", "cross-site").
		WithHeader("Origin", "https://other.example")
	crossSite.Post("/contact", nil).AssertStatus(419)
	// A valid session token still passes when Fetch Metadata does not match.
	crossSite.Post("/contact", url.Values{"_token": {token}}).
		AssertOK().AssertSee("Message submitted.")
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
