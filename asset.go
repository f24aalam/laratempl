package laratempl

import (
	"context"
	"errors"
	"net/url"
	"strings"
	"unicode"

	"github.com/a-h/templ"
	"go.laravel.com/urls"
)

// Asset generates a URL for a file under Laravel's public directory using
// the native application or request origin. It does not look up the file.
func Asset(ctx context.Context, path string) (link templ.SafeURL, err error) {
	if err := assetPath(path); err != nil {
		return "", err
	}
	if ctx == nil {
		return "", errors.New("laratempl: assets require a Laravel application context")
	}
	defer func() {
		if failure := recover(); failure != nil {
			err = assetScopeError(failure, "urls.To")
		}
	}()
	return safeAssetURL(urls.To(ctx, path), false)
}

func assetPath(path string) error {
	parsed, err := url.Parse(path)
	if err != nil || parsed.Scheme != "" || parsed.Host != "" ||
		strings.ContainsAny(path, "?#") || strings.Trim(parsed.Path, "/") == "" ||
		strings.HasPrefix(parsed.Path, "//") || invalidURLCharacters(parsed.Path) {
		return errors.New("laratempl: expected a local asset path")
	}
	for segment := range strings.SplitSeq(parsed.Path, "/") {
		if segment == "." || segment == ".." {
			return errors.New("laratempl: expected a local asset path")
		}
	}
	return nil
}

func safeAssetURL(link string, allowRootRelative bool) (templ.SafeURL, error) {
	parsed, err := url.Parse(link)
	if err == nil && !invalidURLCharacters(parsed.Path) && !strings.HasPrefix(link, "//") {
		absolute := (parsed.Scheme == "http" || parsed.Scheme == "https") &&
			parsed.Hostname() != "" && parsed.User == nil
		relative := allowRootRelative && parsed.Scheme == "" && parsed.Host == "" &&
			strings.HasPrefix(parsed.Path, "/") && !strings.HasPrefix(parsed.Path, "//")
		if absolute || relative {
			if safe := templ.URL(parsed.String()); safe != templ.FailedSanitizationURL {
				return safe, nil
			}
		}
	}
	return "", errors.New("laratempl: generated an invalid asset URL")
}

func invalidURLCharacters(path string) bool {
	return strings.Contains(path, "\\") || strings.ContainsFunc(path, unicode.IsControl)
}
