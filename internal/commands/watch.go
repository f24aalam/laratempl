package commands

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"os/exec"
	"runtime"
	"syscall"
	"time"

	"go.laravel.com/config"
	"go.laravel.com/console"
)

type Watch struct {
	serve bool
}

func (*Watch) Name() string        { return "templ:watch" }
func (*Watch) Description() string { return "Watch templ files and regenerate on changes" }
func (*Watch) LongRunning() bool   { return true }

func (w *Watch) Flags(flags *flag.FlagSet) {
	flags.BoolVar(&w.serve, "serve", false, "Also rebuild and restart the Laravel development server (Unix)")
}

func (w *Watch) Run(ctx context.Context, c *console.Console) error {
	args := []string{"generate", "-watch"}
	if w.serve {
		if runtime.GOOS == "windows" {
			return console.Usagef("run the watcher and server in separate terminals on Windows")
		}
		args = append(args, "-watch-pattern", `[.](go|templ|html)$|[/\\]go[.](mod|sum)$`, "-cmd", "go run . serve")
	}
	path := toolPath(ctx)
	if err := checkTool(path); err != nil {
		return err
	}

	// Let templ clean up its watch files and any server it started before
	// the Go exec timeout kills the CLI.
	cmd := exec.CommandContext(ctx, path, args...)
	cmd.Dir = config.From(ctx).App.BasePath
	cmd.Stdout, cmd.Stderr = c.Stdout(), c.Stderr()
	if runtime.GOOS != "windows" {
		cmd.Cancel = func() error { return cmd.Process.Signal(syscall.SIGTERM) }
	}
	cmd.WaitDelay = 10 * time.Second
	err := cmd.Run()
	if ctx.Err() != nil {
		return ctx.Err()
	}
	if err == nil {
		return nil
	}
	err = fmt.Errorf("templ watcher: %w", err)
	if exit, ok := errors.AsType[*exec.ExitError](err); ok {
		return toolExit(exit.ExitCode(), err)
	}
	return err
}
