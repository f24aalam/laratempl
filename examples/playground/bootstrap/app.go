package bootstrap

import (
	"example.com/laravel-go-templ"
	laravel "go.laravel.com"

	"app/resources"
	"app/routes"
)

func Options() laravel.Options {
	return laravel.Options{
		Packages: []laravel.Package{laraveltempl.New()},
		Routes: laravel.Routes{
			Web:    routes.Web,
			Health: "/up",
		},
		Views: resources.Views,
	}
}
