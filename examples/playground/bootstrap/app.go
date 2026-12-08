package bootstrap

import (
	"github.com/f24aalam/laravel-go-templ"
	laravel "go.laravel.com"

	"app/resources"
	"app/routes"
)

func Options() laravel.Options {
	return laravel.Options{
		Packages: []laravel.Package{templ.New()},
		Routes: laravel.Routes{
			Web:    routes.Web,
			Health: "/up",
		},
		Views: resources.Views,
	}
}
