package laratempl_test

import (
	"bytes"
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/f24aalam/laratempl"
	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/laraveltest"
	"go.laravel.com/vite"
)

func assetApp(t *testing.T) context.Context {
	t.Helper()
	return laraveltest.New(t, laravel.Options{
		Configure: func(cfg *config.Config, _ *config.Env) {
			cfg.App.BasePath = t.TempDir()
			cfg.App.Debug = true
			cfg.App.URL = "https://app.example/site"
		},
	}).Context()
}

func writeAsset(t *testing.T, path, contents string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(contents), 0o600); err != nil {
		t.Fatal(err)
	}
}

func TestViteNativeTags(t *testing.T) {
	for _, mode := range []string{"development", "production"} {
		t.Run(mode, func(t *testing.T) {
			ctx := assetApp(t)
			assets := vite.From(ctx)
			assets.BuildDir = "bundle"
			assets.HotFile = filepath.Join(assets.PublicDir, "custom.hot")
			const css, js = "resources/css/app.css", "resources/js/app.js"
			if mode == "development" {
				writeAsset(t, assets.HotFile, "https://localhost:5174/vite\n")
			} else {
				writeAsset(t, filepath.Join(assets.PublicDir, assets.BuildDir, ".vite", "manifest.json"), `{
					"resources/css/app.css":{"file":"app-123.css"},
					"resources/js/app.js":{"file":"app-123.js","css":["app-123.css"],"imports":["chunk"],"integrity":"sha384-demo"},
					"chunk":{"file":"dep-123.js","css":["dep-123.css"]}
				}`)
			}
			for _, entries := range [][]string{{css}, {js}, {css, js, js}} {
				t.Run(strings.Join(entries, "+"), func(t *testing.T) {
					want, err := assets.Tags(ctx, entries...)
					if err != nil {
						t.Fatal(err)
					}
					var body bytes.Buffer
					if err := laratempl.Vite(entries...).Render(ctx, &body); err != nil {
						t.Fatal(err)
					}
					if body.String() != string(want) {
						t.Fatalf("tags differ from Laravel:\n%s\nwant:\n%s", body.String(), want)
					}
				})
			}
		})
	}
}

func TestViteErrors(t *testing.T) {
	if err := laratempl.Vite("app.js").Render(t.Context(), &bytes.Buffer{}); err == nil {
		t.Fatal("missing application context succeeded")
	}
	ctx := assetApp(t)
	assets := vite.From(ctx)
	path := filepath.Join(assets.PublicDir, "build", "manifest.json")
	for _, tt := range []struct{ name, manifest, message string }{
		{"missing manifest", "", "manifest can't be read"},
		{"invalid manifest", "invalid", "isn't a Vite manifest"},
		{"missing entry", "{}", "isn't in the manifest"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			if tt.manifest != "" {
				writeAsset(t, path, tt.manifest)
			}
			var output bytes.Buffer
			err := laratempl.Vite("app.js").Render(ctx, &output)
			if err == nil || !strings.Contains(err.Error(), tt.message) || output.Len() != 0 {
				t.Fatalf("render = %q, %v", output.String(), err)
			}
			if tt.manifest == "" && !errors.Is(err, vite.ErrNoManifest) {
				t.Fatal("native error identity was lost")
			}
		})
	}
}

func TestViteNonceIsolation(t *testing.T) {
	ctx := assetApp(t)
	writeAsset(t, vite.From(ctx).HotFile, "http://localhost:5173")
	component := laratempl.Vite("app.js")
	for _, nonce := range []string{"first", "second", ""} {
		t.Run("nonce-"+nonce, func(t *testing.T) {
			t.Parallel()
			request := vite.WithCSPNonce(ctx, nonce)
			var output bytes.Buffer
			if err := component.Render(request, &output); err != nil {
				t.Fatal(err)
			}
			if got := laratempl.CSPNonce(request); got != nonce {
				t.Fatalf("nonce = %q, want %q", got, nonce)
			}
			if nonce == "" && strings.Contains(output.String(), "nonce=") ||
				nonce != "" && strings.Count(output.String(), `nonce="`+nonce+`"`) != 2 {
				t.Fatalf("unexpected nonce attributes: %s", &output)
			}
		})
	}
	if laratempl.CSPNonce(nil) != "" || laratempl.CSPNonce(ctx) != "" {
		t.Fatal("nonce outside its context")
	}
}
