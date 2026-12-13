package laratempl_test

import (
	"context"
	"errors"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	templruntime "github.com/a-h/templ/runtime"
	"github.com/f24aalam/laratempl"
	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/console"
	"go.laravel.com/laraveltest"
)

const source = "package views\n\ntempl Welcome() {\n<div>Welcome</div>\n}\n"

func TestTemplCommandDiscoveryAndUsage(t *testing.T) {
	client := laraveltest.New(t, commandOptions(t.TempDir()))
	list := client.Command("list").AssertSuccessful()
	for _, name := range []string{"templ:install", "templ:generate", "templ:watch", "templ:fmt"} {
		list.AssertOutputContains(name)
		client.Command(name + " --help").AssertSuccessful().AssertOutputContains(name)
	}
	client.Command("templ:generate --help").AssertOutputContains("--file")
	client.Command("templ:watch --help").AssertOutputContains("--serve")
	client.Command("templ:fmt --help").AssertOutputContains("PATH")
	client.Command("templ:generate --file").AssertExitCode(2)
	client.Command("templ:fmt first second").AssertExitCode(2)
	client.Command("templ:install unexpected").AssertExitCode(2)
}

func TestMissingTemplTool(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, filepath.Join(dir, "go.mod"), []byte("module example.test/consumer\n\ngo 1.27.5\n"), 0o644)
	client := laraveltest.New(t, commandOptions(dir))
	for _, name := range []string{"templ:generate", "templ:fmt", "templ:watch"} {
		client.Command(name).AssertExitCode(1).AssertErrorOutputContains("Run templ:install")
	}
}

func TestTemplInstallIsIdempotent(t *testing.T) {
	dir := t.TempDir()
	mod := filepath.Join(dir, "go.mod")
	writeFile(t, mod, []byte("module example.test/consumer\n\ngo 1.27.5\n"), 0o644)
	client := laraveltest.New(t, commandOptions(dir))
	client.Command("templ:install").AssertSuccessful()
	registered := readFile(t, mod)
	if !strings.Contains(registered, "tool github.com/a-h/templ/cmd/templ") ||
		!strings.Contains(registered, "github.com/a-h/templ v0.3.1118") {
		t.Fatalf("templ tool or version missing from go.mod:\n%s", registered)
	}
	sums := readFile(t, filepath.Join(dir, "go.sum"))
	client.Command("templ:install").AssertSuccessful()
	if readFile(t, mod) != registered || readFile(t, filepath.Join(dir, "go.sum")) != sums {
		t.Fatal("repeated registration changed the module files")
	}
}

func TestTemplInstallKeepsNewerRuntime(t *testing.T) {
	dir := t.TempDir()
	// A local module makes this test independent of future templ releases.
	writeFile(t, filepath.Join(dir, "templ", "go.mod"),
		[]byte("module github.com/a-h/templ\n\ngo 1.27.5\n"), 0o644)
	writeFile(t, filepath.Join(dir, "templ", "cmd", "templ", "main.go"),
		[]byte("package main\nfunc main() {}\n"), 0o644)
	mod := filepath.Join(dir, "go.mod")
	writeFile(t, mod, []byte("module example.test/consumer\n\ngo 1.27.5\n\n"+
		"require github.com/a-h/templ v0.3.9999\nreplace github.com/a-h/templ => ./templ\n"), 0o644)

	laraveltest.New(t, commandOptions(dir)).Command("templ:install").AssertSuccessful()
	registered := readFile(t, mod)
	if !strings.Contains(registered, "github.com/a-h/templ v0.3.9999") ||
		!strings.Contains(registered, "tool github.com/a-h/templ/cmd/templ") {
		t.Fatalf("registration changed the selected runtime:\n%s", registered)
	}
}

func TestTemplGenerateAndFormatInApplicationDirectory(t *testing.T) {
	dir := t.TempDir()
	writeFixtureModule(t, dir)
	client := laraveltest.New(t, commandOptions(dir))

	// These paths are deliberately outside the conventional resources/views.
	first := filepath.Join("other views", "welcome.templ")
	second := filepath.Join("other views", "second.templ")
	writeFile(t, filepath.Join(dir, first), []byte(source), 0o644)
	secondSource := strings.ReplaceAll(source, "Welcome", "Second")
	writeFile(t, filepath.Join(dir, second), []byte(secondSource), 0o644)

	client.CommandArgs([]string{"templ:fmt", first}).AssertSuccessful()
	formatted := strings.Replace(source, "<div>", "\t<div>", 1)
	if got := readFile(t, filepath.Join(dir, first)); got != formatted {
		t.Fatalf("formatted template = %q, want %q", got, formatted)
	}
	if got := readFile(t, filepath.Join(dir, second)); got != secondSource {
		t.Fatalf("formatting one file changed another: %q", got)
	}

	client.CommandArgs([]string{"templ:generate", "--file", first}).AssertSuccessful()
	firstGo := filepath.Join(dir, "other views", "welcome_templ.go")
	secondGo := filepath.Join(dir, "other views", "second_templ.go")
	if !strings.Contains(readFile(t, firstGo), "func Welcome(") {
		t.Fatal("generated file does not contain Welcome")
	}
	if _, err := os.Stat(secondGo); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("single-file generation should leave second_templ.go absent, stat returned %v", err)
	}
	client.Command("templ:generate").AssertSuccessful()
	if !strings.Contains(readFile(t, secondGo), "func Second(") {
		t.Fatal("recursive generation did not find the second template")
	}
	client.Command("templ:fmt").AssertSuccessful()
	if got := readFile(t, filepath.Join(dir, second)); got == secondSource {
		t.Fatal("default formatting did not find the second template")
	}

	writeFile(t, filepath.Join(dir, first), []byte("package views\n\ntempl Broken() {\n<div>\n"), 0o644)
	client.Command("templ:generate").AssertExitCode(1).AssertErrorOutputContains("welcome.templ")
	client.CommandArgs([]string{"templ:fmt", first}).AssertExitCode(1).AssertErrorOutputContains("welcome.templ")
}

func TestTemplWatchStopsOnCancellation(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("templ watch file cleanup requires a shutdown signal")
	}
	dir := t.TempDir()
	writeFixtureModule(t, dir)
	t.Setenv("TEMPL_DEV_MODE_ROOT", t.TempDir())
	template := filepath.Join(dir, "views", "welcome.templ")
	writeFile(t, template, []byte(source), 0o644)
	app, err := laravel.New(commandOptions(dir))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = app.Close() })

	ctx, cancel := context.WithTimeout(t.Context(), 15*time.Second)
	defer cancel()
	exited := make(chan error, 1)
	go func() {
		exited <- app.Call(ctx, console.New(nil, io.Discard, io.Discard), "templ:watch")
	}()

	watchFile := templruntime.GetDevModeTextFileName(template)
	ticker := time.NewTicker(20 * time.Millisecond)
	defer ticker.Stop()
	for {
		if _, err := os.Stat(watchFile); err == nil {
			break
		}
		select {
		case err := <-exited:
			t.Fatalf("watcher exited before generating templates: %v", err)
		case <-ctx.Done():
			t.Fatal("watcher did not generate templates")
		case <-ticker.C:
		}
	}
	cancel()
	select {
	case err := <-exited:
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("watcher returned %v, want context.Canceled", err)
		}
	case <-time.After(12 * time.Second):
		t.Fatal("watcher did not stop after cancellation")
	}
	if _, err := os.Stat(watchFile); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("watch file should be removed after cancellation, stat returned %v", err)
	}
}

func TestTemplGenerationBootstrapsUnbuildableModule(t *testing.T) {
	dir := t.TempDir()
	writeFixtureModule(t, dir)
	writeFile(t, filepath.Join(dir, "views", "welcome.templ"), []byte(source), 0o644)
	writeFile(t, filepath.Join(dir, "main.go"), []byte("package main\nimport \"example.test/consumer/views\"\nfunc main() { _ = views.Welcome() }\n"), 0o644)

	run := func(program string, args ...string) ([]byte, error) {
		t.Helper()
		cmd := exec.CommandContext(t.Context(), program, args...)
		cmd.Dir = dir
		cmd.Env = append(os.Environ(), "GOPROXY=off", "GOTOOLCHAIN=local", "GOWORK=off", "GOFLAGS=")
		return cmd.CombinedOutput()
	}
	goTool := filepath.Join(runtime.GOROOT(), "bin", "go")
	if output, err := run(goTool, "build", "-buildvcs=false", "./..."); err == nil || !strings.Contains(string(output), "example.test/consumer/views") {
		t.Fatalf("build should fail when generated Go is absent: %v\n%s", err, output)
	}
	if output, err := run(goTool, "tool", "templ", "generate"); err != nil {
		t.Fatalf("independent generation: %v\n%s", err, output)
	}
	if output, err := run(goTool, "build", "-buildvcs=false", "./..."); err != nil {
		t.Fatalf("build after generation: %v\n%s", err, output)
	}
}

func commandOptions(dir string) laravel.Options {
	return laravel.Options{
		Env:      config.NewEnv(map[string]string{"OTEL_SDK_DISABLED": "true"}),
		Packages: []laravel.Package{laratempl.New()},
		Configure: func(cfg *config.Config, _ *config.Env) {
			cfg.App.BasePath = dir
		},
	}
}

func writeFixtureModule(t *testing.T, dir string) {
	t.Helper()
	writeFile(t, filepath.Join(dir, "go.mod"), []byte("module example.test/consumer\n\ngo 1.27.5\n"), 0o644)
	laraveltest.New(t, commandOptions(dir)).Command("templ:install").AssertSuccessful()
}

func writeFile(t *testing.T, path string, data []byte, mode os.FileMode) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, data, mode); err != nil {
		t.Fatal(err)
	}
}

func readFile(t *testing.T, path string) string {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

func TestScaffoldCommands(t *testing.T) {
	dir := t.TempDir()
	client := laraveltest.New(t, commandOptions(dir))
	list := client.Command("list").AssertSuccessful()
	for _, name := range []string{"make:component", "make:layout", "make:view"} {
		list.AssertOutputContains(name)
		client.Command(name + " --help").AssertSuccessful().AssertOutputContains("NAME")
		client.Command(name).AssertExitCode(2)
		client.Command(name + " Good Extra").AssertExitCode(2)
		client.CommandArgs([]string{name, "../Escape"}).AssertExitCode(1).
			AssertErrorOutputContains("invalid template name")
	}
	client.Command("make:component Button").AssertSuccessful()
	client.Command("make:component Forms/TextInput").AssertSuccessful()
	client.Command("make:layout Shell/App").AssertSuccessful()
	client.Command("make:view Auth/Login").AssertSuccessful()
	client.Command("make:view Dashboard").AssertSuccessful()
	for path, expected := range map[string]string{
		"components/button.templ":           "templ Button()",
		"components/forms/text_input.templ": "templ TextInput()",
		"layouts/shell/app.templ":           "{ children... }",
		"auth/login.templ":                  "package auth",
		"dashboard.templ":                   "<h1>Dashboard</h1>",
	} {
		if got := readFile(t, filepath.Join(dir, "resources", "views", path)); !strings.Contains(got, expected) {
			t.Errorf("%s missing %q: %s", path, expected, got)
		}
	}
	button := filepath.Join(dir, "resources", "views", "components", "button.templ")
	before := readFile(t, button)
	client.Command("make:component Button").AssertExitCode(1).AssertErrorOutputContains("already exists")
	if got := readFile(t, button); got != before {
		t.Fatal("the command overwrote an existing file")
	}
}

func TestScaffoldCompilesInConsumer(t *testing.T) {
	dir := t.TempDir()
	writeFixtureModule(t, dir)
	client := laraveltest.New(t, commandOptions(dir))
	for _, command := range []string{"make:component Forms/APIInput", "make:layout App", "make:view Admin/Users"} {
		client.Command(command).AssertSuccessful()
	}
	client.Command("templ:generate").AssertSuccessful()

	for _, command := range [][]string{{"go", "tool", "templ", "fmt", "-fail", "."}, {"go", "build", "-mod=mod", "./..."}} {
		cmd := exec.CommandContext(t.Context(), command[0], command[1:]...)
		cmd.Dir = dir
		if output, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("%v: %v\n%s", command, err, output)
		}
	}
}
