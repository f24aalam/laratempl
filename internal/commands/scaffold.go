package commands

import (
	"context"

	"github.com/f24aalam/laratempl/internal/scaffold"
	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/console"
)

type Scaffold struct {
	name, description, directory, stub string
}

func Scaffolds() []laravel.Command {
	return []laravel.Command{
		Scaffold{"make:component", "Create a templ component", "components", `templ {{name}}() {
	<button type="button">{{name}}</button>
}
`},
		Scaffold{"make:layout", "Create a templ layout", "layouts", `templ {{name}}(title string) {
	<!DOCTYPE html>
	<html lang="en">
		<head>
			<meta charset="utf-8"/>
			<meta name="viewport" content="width=device-width, initial-scale=1"/>
			<title>{ title }</title>
		</head>
		<body>
			{ children... }
		</body>
	</html>
}
`},
		Scaffold{"make:view", "Create a templ view", "", `templ {{name}}() {
	<main>
		<h1>{{name}}</h1>
	</main>
}
`},
	}
}

func (s Scaffold) Name() string        { return s.name }
func (s Scaffold) Description() string { return s.description }

func (Scaffold) Arguments() []laravel.Argument {
	return []laravel.Argument{{Name: "NAME", Required: true, Description: "Template name, optionally prefixed by directories such as Admin/Users"}}
}

func (s Scaffold) Run(ctx context.Context, c *console.Console) error {
	file, err := scaffold.Create(config.From(ctx).App.BasePath, s.directory, c.Args[0], s.stub)
	if err != nil {
		return err
	}
	c.Success("Created " + file)
	return nil
}
