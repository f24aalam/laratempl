// Package laraveltempl renders templ components as Laravel Go responses.
package laraveltempl

import laravel "go.laravel.com"

type bridge struct{}

var _ laravel.Package = bridge{}

// New returns a package for laravel.Options.Packages. Rendering also works
// without registration because it requires only a request and a component.
func New() laravel.Package {
	return bridge{}
}

func (bridge) Register(*laravel.Registrar) error {
	return nil
}
