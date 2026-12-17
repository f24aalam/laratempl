package laratempl

import (
	"context"
	"errors"
	"io"
	"strings"

	"github.com/a-h/templ"
	"go.laravel.com/vite"
)

// Vite renders Laravel's native tags for the supplied entry points. The render
// context must carry a Laravel application. Group entries in one call to
// share the development client and Laravel's production deduplication.
func Vite(entries ...string) templ.Component {
	return templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
		assets, err := viteService(ctx)
		if err != nil {
			return err
		}
		for _, entry := range entries {
			if err := assetPath(entry); err != nil {
				return err
			}
		}
		tags, err := assets.Tags(ctx, entries...)
		// Tags returns trusted markup from the application's Vite configuration.
		return templ.Raw(tags, err).Render(ctx, w)
	})
}

// ViteAsset resolves a Vite-processed file from an application context.
// Laravel supplies a development URL or a versioned public URL.
func ViteAsset(ctx context.Context, path string) (templ.SafeURL, error) {
	if err := assetPath(path); err != nil {
		return "", err
	}
	assets, err := viteService(ctx)
	if err != nil {
		return "", err
	}
	link, err := assets.Asset(path)
	if err != nil {
		return "", err
	}
	return safeAssetURL(link, true)
}

// CSPNonce returns the nonce attached by Laravel's vite.WithCSPNonce, or an
// empty string when none is attached.
func CSPNonce(ctx context.Context) string {
	if ctx == nil {
		return ""
	}
	return vite.CSPNonce(ctx)
}

func viteService(ctx context.Context) (assets *vite.Vite, err error) {
	if ctx == nil {
		return nil, errors.New("laratempl: Vite requires a Laravel application context")
	}
	defer func() {
		if failure := recover(); failure != nil {
			err = assetScopeError(failure, "vite.From")
		}
	}()
	assets = vite.From(ctx)
	if assets == nil {
		return nil, errors.New("laratempl: Laravel Vite service unavailable")
	}
	return assets, nil
}

// Laravel v0.4.0's application-scoped accessors panic when scope is absent.
func assetScopeError(failure any, function string) error {
	if message, ok := failure.(string); ok &&
		strings.HasPrefix(message, function+" needs the application's context, but ctx doesn't carry it:") {
		return errors.New("laratempl: assets require a Laravel application context")
	}
	panic(failure)
}
