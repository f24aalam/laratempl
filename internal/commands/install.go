package commands

import (
	"context"
	"fmt"

	"go.laravel.com/console"
	"golang.org/x/mod/semver"
)

type Install struct{}

func (Install) Name() string        { return "templ:install" }
func (Install) Description() string { return "Register the templ compiler as a Go tool dependency" }

func (Install) Run(ctx context.Context, c *console.Console) error {
	// The tool and runtime share one module and therefore one selected
	// version. Avoid an explicit downgrade if the application selects more.
	selected, err := goOutput(ctx, "list", "-m", "-mod=readonly", "-f",
		`{{if eq .Path "github.com/a-h/templ"}}{{.Version}}{{end}}`, "github.com/a-h/templ...")
	if err != nil {
		return err
	}
	version := toolVersion
	if semver.Compare(selected, version) > 0 {
		version = selected
	}

	_, err = toolRunner(ctx, c).Run(ctx, "go", "get", "-tool", toolPackage+"@"+version)
	if err != nil {
		return processError(fmt.Errorf("register templ %s with Go: %w", version, err))
	}
	c.Success("Registered templ " + version + " as a Go tool.")
	return nil
}
