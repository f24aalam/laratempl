package tests

import (
	"testing"

	"go.laravel.com/config"
	"go.laravel.com/laraveltest"

	"app/bootstrap"
)

func New(t testing.TB, with ...laraveltest.Option) *laraveltest.Client {
	t.Helper()

	options := bootstrap.Options()
	options.Env = config.NewEnv(map[string]string{
		"APP_ENV":           "testing",
		"APP_DEBUG":         "false",
		"APP_KEY":           "base64:AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA=",
		"SESSION_DRIVER":    "memory",
		"OTEL_SDK_DISABLED": "true",
	})

	return laraveltest.New(t, options, with...)
}
