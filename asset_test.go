package laratempl_test

import (
	"errors"
	"path/filepath"
	"testing"

	"github.com/f24aalam/laratempl"
	"go.laravel.com/vite"
)

func TestViteAssetWithoutRequest(t *testing.T) {
	ctx := assetApp(t)
	service := vite.From(ctx)
	service.BuildDir = "bundle"
	const logo = "resources/images/logo.svg"

	if _, err := laratempl.ViteAsset(ctx, logo); !errors.Is(err, vite.ErrNoManifest) {
		t.Fatalf("missing manifest = %v", err)
	}
	writeAsset(t, filepath.Join(service.PublicDir, "bundle", "manifest.json"),
		`{"resources/images/logo.svg":{"file":"assets/logo-123.svg"}}`)
	if got, err := laratempl.ViteAsset(ctx, logo); err != nil || got != "/bundle/assets/logo-123.svg" {
		t.Fatalf("production asset = %q, %v", got, err)
	}
	if _, err := laratempl.ViteAsset(ctx, "missing.svg"); err == nil {
		t.Fatal("missing asset succeeded")
	}

	writeAsset(t, service.HotFile, "https://localhost:5174/vite")
	if got, err := laratempl.ViteAsset(ctx, logo); err != nil || got != "https://localhost:5174/vite/"+logo {
		t.Fatalf("development asset = %q, %v", got, err)
	}
	writeAsset(t, service.HotFile, "javascript:alert(1)")
	if got, err := laratempl.ViteAsset(ctx, logo); err == nil || got != "" {
		t.Fatalf("unsafe development asset = %q, %v", got, err)
	}
}

func TestPublicAsset(t *testing.T) {
	ctx := assetApp(t)
	if got, err := laratempl.Asset(ctx, "/images/logo.svg"); err != nil || got != "https://app.example/site/images/logo.svg" {
		t.Fatalf("public asset = %q, %v", got, err)
	}
	for _, path := range []string{"", "//other.example/logo.svg", "/%2fother.example/logo.svg", "javascript:alert(1)", "https://other.example/logo.svg", "images/%2e%2e/logo.svg", "images/%5clogo.svg", "a.svg#fragment"} {
		if got, err := laratempl.Asset(ctx, path); err == nil || got != "" {
			t.Errorf("public asset for %q = %q, %v", path, got, err)
		}
		if got, err := laratempl.ViteAsset(ctx, path); err == nil || got != "" {
			t.Errorf("Vite asset for %q = %q, %v", path, got, err)
		}
	}
	if _, err := laratempl.Asset(t.Context(), "images/logo.svg"); err == nil {
		t.Fatal("public asset without app context succeeded")
	}
	if _, err := laratempl.ViteAsset(t.Context(), "images/logo.svg"); err == nil {
		t.Fatal("Vite asset without app context succeeded")
	}
}
