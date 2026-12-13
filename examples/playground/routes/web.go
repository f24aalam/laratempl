package routes

import (
	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/routing"

	"app/handlers/authdemo"
	"app/handlers/contact"
	"app/handlers/welcome"
)

func Web(route *routing.Router, _ *config.Config) {
	route.Get("/", welcome.Show).Name("home")
	route.Get("/hello/{name}", welcome.Hello).Name("hello")
	route.Get("/native", welcome.Native).Name("native")
	route.Get("/auth-demo", authdemo.Show).Name("auth-demo.index")
	route.Middleware(auth.Authenticate{}).Get("/auth-demo/preview", authdemo.Preview).Name("auth-demo.preview")
	route.Get("/contact", contact.Show).Name("contact.index")
	route.Post("/contact", contact.Submit).Name("contact.store")
	route.Put("/contact", contact.Update).Name("contact.update")
}
