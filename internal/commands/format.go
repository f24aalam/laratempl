package commands

import (
	"context"
	"path/filepath"

	laravel "go.laravel.com"
	"go.laravel.com/console"
)

type Format struct{}

func (Format) Name() string        { return "templ:fmt" }
func (Format) Description() string { return "Format templ source files with the official formatter" }

func (Format) Arguments() []laravel.Argument {
	return []laravel.Argument{{Name: "PATH", Description: "Templ file or directory, defaults to the application root"}}
}

func (Format) Run(ctx context.Context, c *console.Console) error {
	path := "."
	if len(c.Args) > 0 {
		path = filepath.Clean(c.Args[0])
	}
	return runTool(ctx, c, "fmt", "--", path)
}
