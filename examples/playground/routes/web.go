package routes

import (
	"go.laravel.com/config"
	"go.laravel.com/routing"

	"app/handlers/contact"
	"app/handlers/welcome"
)

func Web(route *routing.Router, _ *config.Config) {
	route.Get("/", welcome.Show)
	route.Get("/hello/{name}", welcome.Hello)
	route.Get("/native", welcome.Native)
	route.Get("/contact", contact.Show)
	route.Post("/contact", contact.Submit)
	route.Put("/contact", contact.Update)
}
