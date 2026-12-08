package commands

import (
	"context"
	"flag"

	"go.laravel.com/console"
)

type Generate struct {
	file string
}

func (*Generate) Name() string        { return "templ:generate" }
func (*Generate) Description() string { return "Compile templ files into Go" }

func (g *Generate) Flags(flags *flag.FlagSet) {
	flags.StringVar(&g.file, "file", "", "Generate a single templ file")
}

func (g *Generate) Run(ctx context.Context, c *console.Console) error {
	if g.file != "" {
		return runTool(ctx, c, "generate", "-f", g.file)
	}
	return runTool(ctx, c, "generate")
}
