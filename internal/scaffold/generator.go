package scaffold

import (
	"crypto/rand"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path"
	"strings"
)

// Create writes a template under the application's views directory. Body is
// an internal stub containing the component signature and body.
func Create(base, group, name, body string) (string, error) {
	dirs, component, filename, err := names(name)
	if err != nil {
		return "", err
	}
	parts := []string{"resources", "views"}
	if group != "" {
		parts = append(parts, group)
	}
	parts = append(parts, dirs...)
	destination := path.Join(append(parts, filename)...)

	root, err := os.OpenRoot(base)
	if err != nil {
		return "", err
	}
	defer root.Close()
	dir, err := openDirectories(root, parts)
	if err != nil {
		return "", fmt.Errorf("open views directory: %w", err)
	}
	defer dir.Close()

	for _, candidate := range []string{filename, strings.TrimSuffix(filename, ".templ") + "_templ.go"} {
		if _, err := dir.Lstat(candidate); err == nil {
			return "", fmt.Errorf("%s already exists", path.Join(path.Dir(destination), candidate))
		} else if !errors.Is(err, fs.ErrNotExist) {
			return "", err
		}
	}
	pkg, err := packageName(dir, parts[len(parts)-1], component, filename)
	if err != nil {
		return "", err
	}
	source := "package " + pkg + "\n\n" + strings.ReplaceAll(body, "{{name}}", component)
	if err := publish(dir, filename, source); err != nil {
		if errors.Is(err, fs.ErrExist) {
			return "", fmt.Errorf("%s already exists", destination)
		}
		return "", fmt.Errorf("create %s: %w", destination, err)
	}
	return destination, nil
}

func openDirectories(parent *os.Root, parts []string) (*os.Root, error) {
	name := parts[0]
	if err := parent.Mkdir(name, 0o755); err != nil && !errors.Is(err, fs.ErrExist) {
		return nil, err
	}
	info, err := parent.Lstat(name)
	if err != nil {
		return nil, err
	}
	if !info.IsDir() {
		return nil, fmt.Errorf("%q must be a directory with no symbolic links", name)
	}
	child, err := parent.OpenRoot(name)
	if err != nil {
		return nil, err
	}
	opened, err := child.Stat(".")
	if err != nil || !os.SameFile(info, opened) {
		child.Close()
		return nil, fmt.Errorf("directory %q changed while opening it", name)
	}
	if len(parts) == 1 {
		return child, nil
	}
	defer child.Close()
	return openDirectories(child, parts[1:])
}

func publish(dir *os.Root, name, source string) error {
	temp := ".laratempl-" + rand.Text()
	file, err := dir.OpenFile(temp, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
	if err != nil {
		return err
	}
	defer dir.Remove(temp)
	_, err = file.WriteString(source)
	if err := errors.Join(err, file.Close()); err != nil {
		return err
	}
	// Linking publishes the complete file atomically and fails if name exists.
	return dir.Link(temp, name)
}
