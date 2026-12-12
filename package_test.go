package laratempl_test

import (
	"testing"

	"github.com/f24aalam/laratempl"
	laravel "go.laravel.com"
	"go.laravel.com/config"
)

func TestPackageRegisters(t *testing.T) {
	app, err := laravel.New(laravel.Options{
		Env:      config.NewEnv(map[string]string{"OTEL_SDK_DISABLED": "true"}),
		Packages: []laravel.Package{laratempl.New()},
	})
	if err != nil {
		t.Fatalf("booting Laravel with LaraTempl: %v", err)
	}
	t.Cleanup(func() {
		if err := app.Close(); err != nil {
			t.Errorf("closing Laravel: %v", err)
		}
	})
}
