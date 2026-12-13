package bootstrap

import (
	"github.com/f24aalam/laratempl"
	laravel "go.laravel.com"
	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/web"

	"app/authdemo"
	"app/resources"
	"app/routes"
)

func Options() laravel.Options {
	return laravel.Options{
		Packages: []laravel.Package{laratempl.New()},
		Routes: laravel.Routes{
			Web:    routes.Web,
			Health: "/up",
		},
		Middleware: func(m *laravel.Middleware, _ *config.Config) {
			m.Web.Append(auth.Session[authdemo.User]{})
		},
		Views:  resources.Views,
		Errors: web.Errors{DontFlash: []string{"_token", "access_token", "api_key"}},
	}
}
