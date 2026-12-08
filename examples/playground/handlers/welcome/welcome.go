package welcome

import (
	"example.com/laravel-go-templ"
	"go.laravel.com/web"

	"app/resources/views"
)

func Show(r *web.Request) *web.Response {
	return laraveltempl.Render(r, views.Welcome("", []string{"Typed components", "Reusable layouts", "Automatic HTML escaping"}))
}

func Hello(r *web.Request) *web.Response {
	return laraveltempl.Render(r, views.Welcome(r.PathValue("name"), nil))
}

func Native(_ *web.Request) *web.Response {
	return web.View("app", "Laravel Go native view")
}
