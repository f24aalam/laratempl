package commands

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"path/filepath"

	"go.laravel.com/console"
)

type Install struct{}

func (Install) Name() string        { return "templ:install" }
func (Install) Description() string { return "Install the pinned templ CLI for this application" }

func (Install) Run(ctx context.Context, c *console.Console) error {
	path := toolPath(ctx)
	switch err := checkTool(path); {
	case err == nil:
		c.Info("templ " + toolVersion + " is already installed.")
		return nil
	case !errors.Is(err, fs.ErrNotExist):
		return err
	}

	if _, err := toolRunner(c).Env("GOBIN", filepath.Dir(path)).Run(ctx, "go", "install", toolPackage+"@"+toolVersion); err != nil {
		return processError(fmt.Errorf("install templ %s with Go: %w", toolVersion, err))
	}
	if err := checkTool(path); err != nil {
		return err
	}
	c.Success("Installed templ " + toolVersion + ".")
	return nil
}
