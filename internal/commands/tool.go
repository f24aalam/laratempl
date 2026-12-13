package commands

import (
	"context"

	"errors"
	"fmt"
	"os/exec"

	"strings"

	"go.laravel.com/config"
	"go.laravel.com/console"
	"go.laravel.com/process"
)

const (
	toolPackage = "github.com/a-h/templ/cmd/templ"
	toolVersion = "v0.3.1118"
)

func applicationDir(ctx context.Context) string {
	return config.From(ctx).App.BasePath
}

func goOutput(ctx context.Context, args ...string) (string, error) {
	cmd := exec.CommandContext(ctx, "go", args...)
	cmd.Dir = applicationDir(ctx)
	output, err := cmd.Output()
	if exit, ok := errors.AsType[*exec.ExitError](err); ok {
		return "", toolExit(exit.ExitCode(), fmt.Errorf("go %s: %w: %s", args[0], err, strings.TrimSpace(string(exit.Stderr))))
	}
	return strings.TrimSpace(string(output)), err
}

func checkTool(ctx context.Context) error {
	output, err := goOutput(ctx, "tool")
	if err != nil {
		return err
	}
	for field := range strings.FieldsSeq(output) {
		if strings.Trim(field, "()") == toolPackage {
			return nil
		}
	}
	return fmt.Errorf("templ is not registered. Run templ:install or go get -tool %s@%s", toolPackage, toolVersion)
}

func toolRunner(ctx context.Context, c *console.Console) *process.Runner {
	return process.Stdout(c.Stdout()).Dir(applicationDir(ctx)).Stderr(c.Stderr()).Timeout(0).Quietly().EnsureSuccessful()
}

func runTool(ctx context.Context, c *console.Console, args ...string) error {
	if err := checkTool(ctx); err != nil {
		return err
	}
	_, err := toolRunner(ctx, c).Run(ctx, "go", append([]string{"tool", toolPackage}, args...)...)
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
