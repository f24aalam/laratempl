package laratempl_test

import (
	"context"
	"testing"

	"github.com/f24aalam/laratempl"
	"go.laravel.com/session"
)

func TestSessionReadsNativeValuesAndFlash(t *testing.T) {
	s := session.New("", nil)
	s.Put("preferences", map[string]any{"count": 3, "enabled": false})
	s.Put("empty", "")
	s.Put("null", nil)
	s.Put(session.UserIDKey, "123")
	s.Put("url.intended", "https://example.com")
	s.Put("credentials.access_token", "secret")
	s.Flash("status", "Saved")
	withRenderContext(t, s, func(ctx context.Context) {
		type preferences struct {
			Count   int  `json:"count"`
			Enabled bool `json:"enabled"`
		}
		if got, ok := laratempl.Session[preferences](ctx, "preferences"); !ok || got != (preferences{Count: 3}) {
			t.Errorf("preferences = %#v, %t", got, ok)
		}
		if got, ok := laratempl.Session[int](ctx, "preferences.count"); !ok || got != 3 {
			t.Errorf("count = %d, %t", got, ok)
		}
		if got, ok := laratempl.Session[string](ctx, "empty"); !ok || got != "" {
			t.Errorf("empty = %q, %t", got, ok)
		}
		if got, ok := laratempl.Session[string](ctx, "preferences.count"); ok || got != "" {
			t.Errorf("wrong type = %q, %t", got, ok)
		}
		for _, key := range []string{"missing", "null", session.UserIDKey, "_auth", "url", "url.intended", "credentials.access_token"} {
			if got, ok := laratempl.Session[any](ctx, key); ok || got != nil {
				t.Errorf("Session(%q) = %#v, %t", key, got, ok)
			}
		}
		for range 2 {
			if got, ok := laratempl.Session[string](ctx, "status"); !ok || got != "Saved" {
				t.Errorf("flash = %q, %t", got, ok)
			}
		}
	})
}

func TestSessionWithoutNativeSession(t *testing.T) {
	check := func(ctx context.Context) {
		if got, ok := laratempl.Session[int](ctx, "count"); got != 0 || ok {
			t.Errorf("Session = %d, %t", got, ok)
		}
	}
	check(nil)
	check(t.Context())
	withRenderContext(t, nil, check)
}
