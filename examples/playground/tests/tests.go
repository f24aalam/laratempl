package tests

import (
	"os"
	"path/filepath"
	"testing"

	"go.laravel.com/config"
	"go.laravel.com/laraveltest"

	"app/bootstrap"
)

func New(t testing.TB, with ...laraveltest.Option) *laraveltest.Client {
	t.Helper()

	base := t.TempDir()
	build := filepath.Join(base, "public", "build")
	if err := os.MkdirAll(build, 0o755); err != nil {
		t.Fatal(err)
	}
	const manifest = `{
		"resources/css/app.css":{"file":"assets/app-test.css"},
		"resources/js/app.js":{"file":"assets/app-test.js"},
		"resources/images/logo.svg":{"file":"assets/logo-test.svg"}
	}`
	if err := os.WriteFile(filepath.Join(build, "manifest.json"), []byte(manifest), 0o600); err != nil {
		t.Fatal(err)
	}
	return NewAt(t, base, with...)
}

// NewAt runs the playground with a specific public directory under base.
func NewAt(t testing.TB, base string, with ...laraveltest.Option) *laraveltest.Client {
	t.Helper()

	options := bootstrap.Options()
	options.Configure = func(cfg *config.Config, _ *config.Env) {
		cfg.App.BasePath = base
	}

	options.Env = config.NewEnv(map[string]string{
		"APP_ENV":           "testing",
		"APP_DEBUG":         "false",
		"APP_KEY":           "base64:AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA=",
		"SESSION_DRIVER":    "memory",
		"OTEL_SDK_DISABLED": "true",
	})

	return laraveltest.New(t, options, with...)
}
