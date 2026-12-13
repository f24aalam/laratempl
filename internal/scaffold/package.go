package scaffold

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"strings"

	templparser "github.com/a-h/templ/parser/v2"
)

func packageName(dir *os.Root, fallback, component, destination string) (string, error) {
	entries, err := fs.ReadDir(dir.FS(), ".")
	if err != nil {
		return "", err
	}
	var pkg string
	for _, entry := range entries {
		name := entry.Name()
		// The destination is checked before scanning and claimed atomically
		// at publication, including when another scaffold creates it here.
		if name == destination || entry.IsDir() || strings.HasPrefix(name, ".") || strings.HasPrefix(name, "_") ||
			(!strings.HasSuffix(name, ".go") && !strings.HasSuffix(name, ".templ")) {
			continue
		}
		if !entry.Type().IsRegular() {
			return "", fmt.Errorf("%s must be a regular source file", name)
		}
		source, err := dir.ReadFile(name)
		if err != nil {
			return "", err
		}
		file, err := parseSource(name, string(source))
		if err != nil {
			return "", fmt.Errorf("inspect %s: %w", name, err)
		}
		current := file.Name.Name
		if strings.HasSuffix(name, "_test.go") && strings.HasSuffix(current, "_test") {
			continue
		}
		if pkg != "" && pkg != current {
			return "", fmt.Errorf("conflicting Go packages %q and %q in destination directory", pkg, current)
		}
		pkg = current
		if file.Scope.Lookup(component) != nil {
			return "", fmt.Errorf("component %s conflicts with a declaration in %s", component, name)
		}
	}
	if pkg == "" {
		pkg = fallback
	}
	if !token.IsIdentifier(pkg) || pkg == "_" {
		return "", fmt.Errorf("invalid Go package name %q", pkg)
	}
	return pkg, nil
}

func parseSource(name, source string) (*ast.File, error) {
	if strings.HasSuffix(name, ".templ") {
		file, err := templparser.ParseString(source)
		if err != nil {
			return nil, err
		}
		// Present only the Go declarations and template signatures to go/parser.
		var decls strings.Builder
		decls.WriteString(file.Package.Expression.Value + "\n")
		for _, node := range file.Nodes {
			switch node := node.(type) {
			case *templparser.HTMLTemplate:
				decls.WriteString("func " + node.Expression.Value + " {}\n")
			case *templparser.CSSTemplate:
				decls.WriteString("func " + node.Expression.Value + " {}\n")
			case *templparser.ScriptTemplate:
				decls.WriteString("func " + node.Name.Value + "(" + node.Parameters.Value + ") {}\n")
			case *templparser.TemplateFileGoExpression:
				decls.WriteString(node.Expression.Value + "\n")
			}
		}
		source = decls.String()
	}
	return parser.ParseFile(token.NewFileSet(), name, source, 0)
}
