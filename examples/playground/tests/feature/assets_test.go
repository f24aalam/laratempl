package feature_test

import (
	"bytes"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"testing/fstest"

	"app/tests"

	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/laraveltest"
	"go.laravel.com/routing"
	"go.laravel.com/vite"
	"go.laravel.com/web"
)

func TestPlaygroundViteDevelopment(t *testing.T) {
	base := t.TempDir()
	public := filepath.Join(base, "public")
	if err := os.MkdirAll(public, 0o755); err != nil {
		t.Fatal(err)
	}
	const origin = "http://localhost:5174"
	if err := os.WriteFile(filepath.Join(public, "hot"), []byte(origin), 0o600); err != nil {
		t.Fatal(err)
	}
	client := tests.NewAt(t, base, laraveltest.OptionFunc(func(_ testing.TB, options *laravel.Options) {
		options.Views = fstest.MapFS{
			"native-vite.html": {Data: []byte(`{{vite "resources/css/app.css" "resources/js/app.js"}}`)},
		}
		routes := options.Routes.Web
		options.Routes.Web = func(route *routing.Router, cfg *config.Config) {
			routes(route, cfg)
			route.Get("/native-vite", func(*web.Request) *web.Response {
				return web.View("native-vite", nil)
			})
		}
		middleware := options.Middleware
		options.Middleware = func(m *laravel.Middleware, cfg *config.Config) {
			middleware(m, cfg)
			m.Web.Append(web.MiddlewareFunc(func(r *web.Request, next web.Next) *web.Response {
				nonce := "test-nonce"
				res := next(r.WithContext(vite.WithCSPNonce(r.Context(), nonce)))
				return res.WithHeader("Content-Security-Policy", "script-src 'nonce-"+nonce+"'")
			}))
		}
	}))

	page := client.Get("/").AssertOK().
		AssertHeader("Content-Security-Policy", "script-src 'nonce-test-nonce'").
		AssertSeeHTML(`src="` + origin + `/resources/images/logo.svg"`).
		AssertSeeHTML(`src="http://example.com/images/public-logo.svg"`)
	native := client.Get("/native-vite").AssertOK()
	nativeTags := strings.Split(strings.TrimSpace(native.Body), "\n")
	if len(nativeTags) != 3 || strings.Count(page.Body, "/@vite/client") != 1 {
		t.Fatalf("unexpected Vite client or native tags: %q", native.Body)
	}
	for _, tag := range nativeTags {
		if !strings.Contains(tag, `nonce="test-nonce"`) {
			t.Fatalf("native tag omitted CSP nonce: %s", tag)
		}
		page.AssertSeeHTML(tag)
	}
}

func TestPlaygroundMissingManifestFailsRender(t *testing.T) {
	tests.NewAt(t, t.TempDir()).Get("/").AssertInternalServerError().
		AssertDontSeeHTML("<h1>LaraTempl</h1>").AssertReported(vite.ErrNoManifest)
}

func TestBuiltFrontend(t *testing.T) {
	base := os.Getenv("LARATEMPL_TEST_VITE_BUILD")
	if base == "" {
		t.Skip("set LARATEMPL_TEST_VITE_BUILD to the absolute playground directory after npm run build")
	}
	client := tests.NewAt(t, base)
	page := client.Get("/").AssertOK().
		AssertSeeHTML(`src="http://example.com/images/public-logo.svg"`).
		AssertDontSeeHTML("/@vite/client")
	assets := regexp.MustCompile(`(?:src|href)="(/build/[^"]+\.(?:css|js|svg))"`).FindAllStringSubmatch(page.Body, -1)
	if len(assets) != 3 {
		t.Fatalf("want versioned CSS, JS and SVG in the page, found %v", assets)
	}
	expected := map[string]string{".css": "nav .active", ".js": "playgroundAssets", ".svg": "<svg"}
	for _, asset := range assets {
		path, err := url.Parse(asset[1])
		if err != nil {
			t.Fatal(err)
		}
		extension := filepath.Ext(path.Path)
		content, ok := expected[extension]
		if !ok {
			t.Fatalf("unexpected or repeated asset: %s", path)
		}
		delete(expected, extension)
		client.Get(path.String()).AssertOK().AssertSeeHTML(content)
	}
	logo := client.Get("/images/public-logo.svg").AssertOK()
	if !bytes.Contains([]byte(logo.Body), []byte("<svg")) {
		t.Fatal("public logo was not served")
	}
	client.Get("/images/missing.svg").AssertNotFound()
	client.Get("/native").AssertOK().AssertSee("Laravel Go native view")
}
