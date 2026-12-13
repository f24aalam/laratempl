package authdemo

import (
	"app/authdemo"
	"app/resources/views"

	"github.com/f24aalam/laratempl"
	"go.laravel.com/auth"
	"go.laravel.com/web"
)

func Show(r *web.Request) *web.Response {
	return laratempl.Render(r, views.AuthDemo(authdemo.ViewOwnerPreview(authdemo.PreviewOwner)))
}

func Preview(r *web.Request) *web.Response {
	if err := auth.Authorize(r, authdemo.ViewOwnerPreview(authdemo.PreviewOwner)); err != nil {
		return web.Fail(err)
	}
	return web.HTML("<p>Owner-only preview</p>")
}
