package commands

import (
	"context"
	"debug/buildinfo"
	"errors"
	"fmt"
	"io/fs"
	"path/filepath"
	"runtime"

	"go.laravel.com/config"
	"go.laravel.com/console"
	"go.laravel.com/process"
)

const (
	toolPackage = "github.com/a-h/templ/cmd/templ"
	toolVersion = "v0.3.1118"
)

func toolPath(ctx context.Context) string {
	name := "templ"
	if runtime.GOOS == "windows" {
		name += ".exe"
	}
	return filepath.Join(config.From(ctx).App.BasePath, ".tools", "templ-"+toolVersion, name)
}

func checkTool(path string) error {
	info, err := buildinfo.ReadFile(path)
	switch {
	case errors.Is(err, fs.ErrNotExist):
		return fmt.Errorf("templ %s is missing at %q. Run templ:install: %w", toolVersion, path, err)
	case err != nil:
		return fmt.Errorf("invalid templ tool at %q. Move it aside and run templ:install: %w", path, err)
	case info.Path != toolPackage || info.Main.Version != toolVersion || info.Main.Replace != nil:
		return fmt.Errorf("expected the official templ %s at %q. Move it aside and run templ:install", toolVersion, path)
	default:
		return nil
	}
}

func toolRunner(c *console.Console) *process.Runner {
	return process.Stdout(c.Stdout()).Stderr(c.Stderr()).Timeout(0).Quietly().EnsureSuccessful()
}

func runTool(ctx context.Context, c *console.Console, args ...string) error {
	path := toolPath(ctx)
	if err := checkTool(path); err != nil {
		return err
	}
	_, err := toolRunner(c).Run(ctx, path, args...)
	return processError(err)
}

func processError(err error) error {
	if exit, ok := errors.AsType[*process.ExitError](err); ok {
		return toolExit(exit.Result.ExitCode, err)
	}
	return err
}

func toolExit(code int, err error) error {
	if code > 0 {
		return &console.ExitError{Code: code, Err: err}
	}
	return err
}
