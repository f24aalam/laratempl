package contact

import (
	"net/http"

	"github.com/f24aalam/laratempl"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/resources/views"
)

func Show(r *web.Request) *web.Response {
	return laratempl.Render(r, views.Contact())
}

type messageForm struct {
	Name    string `json:"name"`
	Email   string `json:"email"`
	Message string `json:"message"`
}

func (f *messageForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required),
		rule.Field(&f.Email, rule.Required, rule.Email),
		rule.Field(&f.Message, rule.Required, rule.Min(5)),
	)
}

func Submit(r *web.Request) *web.Response {
	if _, err := r.Validate[messageForm](); err != nil {
		return web.Fail(err)
	}
	return web.RedirectRoute("contact.index").WithStatus(http.StatusSeeOther).With("status", "Message submitted.")
}

func Update(_ *web.Request) *web.Response {
	return web.HTML("<p>Message updated.</p>")
}
