package templ_test

import (
	"testing"

	"github.com/f24aalam/laravel-go-templ"
	laravel "go.laravel.com"
	"go.laravel.com/config"
)

func TestPackageRegisters(t *testing.T) {
	app, err := laravel.New(laravel.Options{
		Env:      config.NewEnv(map[string]string{"OTEL_SDK_DISABLED": "true"}),
		Packages: []laravel.Package{templ.New()},
	})
	if err != nil {
		t.Fatalf("booting Laravel with the templ package: %v", err)
	}
	t.Cleanup(func() {
		if err := app.Close(); err != nil {
			t.Errorf("closing Laravel: %v", err)
		}
	})
}
