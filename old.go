package laratempl

import (
	"context"
	"fmt"
	"strings"
)

// Old returns the scalar old input for a Laravel dot-path field as text.
// Missing fields use the first fallback, or an empty string. Present empty
// fields, structured values, and sensitive fields return an empty string.
func Old(ctx context.Context, field string, fallback ...string) string {
	if field == "" || sensitivePath(field) {
		return ""
	}
	if r, ok := Request(ctx); ok && r.HasSession() {
		if value, present := r.Session().OldInput(field); present {
			switch v := value.(type) {
			case string:
				return v
			case bool, float64:
				return fmt.Sprint(v)
			default:
				return ""
			}
		}
	}
	if len(fallback) > 0 {
		return fallback[0]
	}
	return ""
}

// sensitivePath recognizes common credential field names even inside nested
// records. Applications configure additional exclusions with web.Errors.DontFlash.
func sensitivePath(path string) bool {
	for segment := range strings.SplitSeq(path, ".") {
		switch strings.ToLower(segment) {
		case "password", "password_confirmation", "current_password",
			"new_password", "old_password", "passphrase", "secret", "client_secret",
			"token", "_token", "csrf_token", "access_token", "refresh_token",
			"auth_token", "remember_token", "api_key", "authorization", "otp":
			return true
		}
	}
	return false
}
