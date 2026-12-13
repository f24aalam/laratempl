package scaffold

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"sync"
	"testing"
)

const stub = "templ {{name}}() {\n\t<p>Example</p>\n}\n"

func TestNames(t *testing.T) {
	for _, tt := range []struct {
		input           string
		dirs            []string
		component, file string
	}{
		{"Button", nil, "Button", "button.templ"},
		{"UserCard", nil, "UserCard", "user_card.templ"},
		{"userCard", nil, "UserCard", "user_card.templ"},
		{"user-card", nil, "UserCard", "user_card.templ"},
		{"user_card", nil, "UserCard", "user_card.templ"},
		{"Forms/TextInput", []string{"forms"}, "TextInput", "text_input.templ"},
		{"Admin/UserProfile", []string{"admin"}, "UserProfile", "user_profile.templ"},
		{"HTTPServer", nil, "HTTPServer", "http_server.templ"},
		{"api-client", nil, "APIClient", "api_client.templ"},
		{"UserId", nil, "UserID", "user_id.templ"},
		{"LogoURL", nil, "LogoURL", "logo_url.templ"},
	} {
		dirs, component, file, err := names(tt.input)
		if err != nil || !reflect.DeepEqual(dirs, tt.dirs) || component != tt.component || file != tt.file {
			t.Errorf("names(%q) = %v, %q, %q, %v", tt.input, dirs, component, file, err)
		}
	}
	for _, input := range []string{"", "/", "../Button", "Forms/../Input", "Forms//Input", "/Button", `C:\Button`, "C:/Button", "forms/", "a.b", "Bad Name", "9Items", "type", "Type/Button", "bad__name"} {
		if _, _, _, err := names(input); err == nil {
			t.Errorf("names(%q) accepted an invalid name", input)
		}
	}
}

func TestCreatePackageAndFileProtection(t *testing.T) {
	for _, tt := range []struct {
		name          string
		files         map[string]string
		want, message string
	}{
		{"new directory", nil, "package forms", ""},
		{"Go package", map[string]string{"other.go": "// note\npackage controls\n"}, "package controls", ""},
		{"templ package", map[string]string{"other.templ": "package controls\n\ntempl Other() {\n\t<div></div>\n}\n"}, "package controls", ""},
		{"conflicting packages", map[string]string{"first.go": "package first\n", "second.go": "package second\n"}, "", "conflicting Go packages"},
		{"Go symbol", map[string]string{"other.go": "package forms\nvar Input = 1\n"}, "", "conflicts with a declaration"},
		{"templ symbol", map[string]string{"other.templ": "package forms\n\ntempl Input() {\n\t<div></div>\n}\n"}, "", "conflicts with a declaration"},
		{"Go symbol in templ file", map[string]string{"other.templ": "package forms\n\nconst Input = 1\n"}, "", "conflicts with a declaration"},
		{"existing template", map[string]string{"input.templ": "preserve source"}, "", "already exists"},
		{"existing generated Go", map[string]string{"input_templ.go": "preserve generated output"}, "", "already exists"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			base := t.TempDir()
			const destination = "resources/views/components/forms/input.templ"
			dir := filepath.Dir(filepath.Join(base, destination))
			for name, content := range tt.files {
				testFile(t, filepath.Join(dir, name), content)
			}
			got, err := Create(base, "components", "Forms/Input", stub)
			if tt.message != "" {
				if err == nil || !strings.Contains(err.Error(), tt.message) {
					t.Fatalf("Create = %q, %v, want error containing %q", got, err, tt.message)
				}
			} else {
				if err != nil || got != destination {
					t.Fatalf("Create = %q, %v", got, err)
				}
				if data := contents(t, filepath.Join(dir, "input.templ")); !strings.HasPrefix(data, tt.want+"\n") || !strings.Contains(data, "templ Input()") {
					t.Fatalf("unexpected source: %s", data)
				}
			}
			for name, expected := range tt.files {
				if contents(t, filepath.Join(dir, name)) != expected {
					t.Errorf("changed existing file %s", name)
				}
			}
		})
	}
}

func TestCreateBlocksSymlinkEscapes(t *testing.T) {
	for _, target := range []string{"resources", "resources/views", "resources/views/forms"} {
		t.Run(target, func(t *testing.T) {
			base, outside := t.TempDir(), t.TempDir()
			link := filepath.Join(base, target)
			if err := os.MkdirAll(filepath.Dir(link), 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.Symlink(outside, link); err != nil {
				t.Skipf("symlinks unavailable: %v", err)
			}
			if _, err := Create(base, "", "Forms/Input", stub); err == nil {
				t.Fatal("Create followed a directory symlink")
			}
			entries, err := os.ReadDir(outside)
			if err != nil || len(entries) != 0 {
				t.Fatalf("wrote outside the scaffold directory: %v, %v", entries, err)
			}
		})
	}

	base := t.TempDir()
	testFile(t, filepath.Join(base, "resources", "views"), "regular file")
	if _, err := Create(base, "", "Input", stub); err == nil {
		t.Fatal("Create accepted a file in place of the views directory")
	}
}

func TestConcurrentCreate(t *testing.T) {
	base := t.TempDir()
	results := make(chan error, 12)
	var wg sync.WaitGroup
	for range cap(results) {
		wg.Go(func() {
			_, err := Create(base, "", "Input", stub)
			results <- err
		})
	}
	wg.Wait()
	close(results)
	var successful int
	for err := range results {
		if err == nil {
			successful++
		} else if !strings.Contains(err.Error(), "already exists") {
			t.Error(err)
		}
	}
	if successful != 1 {
		t.Fatalf("%d generators succeeded, want one", successful)
	}
	dir := filepath.Join(base, "resources", "views")
	entries, err := os.ReadDir(dir)
	if err != nil || len(entries) != 1 || entries[0].Name() != "input.templ" {
		t.Fatalf("unexpected output files: %v, %v", entries, err)
	}
	if got := contents(t, filepath.Join(dir, "input.templ")); got != "package views\n\n"+strings.ReplaceAll(stub, "{{name}}", "Input") {
		t.Fatalf("incomplete output: %s", got)
	}
}

func testFile(t *testing.T, path, source string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(source), 0o644); err != nil {
		t.Fatal(err)
	}
}

func contents(t *testing.T, path string) string {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}
