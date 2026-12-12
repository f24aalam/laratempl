package bootstrap

import (
	"github.com/f24aalam/laratempl"
	laravel "go.laravel.com"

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
		Views: resources.Views,
	}
}
