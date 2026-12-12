package contact

import (
	"github.com/f24aalam/laratempl"
	"go.laravel.com/web"

	"app/resources/views"
)

func Show(r *web.Request) *web.Response {
	return laratempl.Render(r, views.Contact())
}

func Submit(_ *web.Request) *web.Response {
	return web.HTML("<p>Message submitted.</p>")
}

func Update(_ *web.Request) *web.Response {
	return web.HTML("<p>Message updated.</p>")
}
