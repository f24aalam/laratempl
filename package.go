// Package templ renders templ components as Laravel Go responses.
package templ

import (
	"github.com/f24aalam/laravel-go-templ/internal/commands"
	laravel "go.laravel.com"
)

type bridge struct{}

var _ laravel.Package = bridge{}

// New returns a Laravel package that registers the templ console commands.
// Render can also be used without registering the package.
func New() laravel.Package {
	return bridge{}
}

func (bridge) Register(r *laravel.Registrar) error {
	r.Commands(commands.Install{}, &commands.Generate{}, &commands.Watch{}, commands.Format{})
	return nil
}
