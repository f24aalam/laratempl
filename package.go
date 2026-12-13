// Package laratempl renders templ components as Laravel Go responses and
// exposes request and form helpers to components.
package laratempl

import (
	"github.com/f24aalam/laratempl/internal/commands"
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
	r.Commands(commands.Scaffolds()...)
	return nil
}
