package scaffold

import (
	"fmt"
	"go/token"
	"regexp"
	"strings"

	"go.laravel.com/str"
)

var nameSegment = regexp.MustCompile(`^[A-Za-z][A-Za-z0-9]*(?:[-_][A-Za-z0-9]+)*$`)

func names(input string) (directories []string, component, file string, err error) {
	segments := strings.Split(input, "/")
	for i, segment := range segments {
		if !nameSegment.MatchString(segment) || token.IsKeyword(segment) {
			return nil, "", "", fmt.Errorf("invalid template name segment %q: use letters and digits, with optional hyphens or underscores", segment)
		}
		snake := str.Snake(segment)
		if i < len(segments)-1 {
			if !token.IsIdentifier(snake) {
				return nil, "", "", fmt.Errorf("invalid Go package name %q", snake)
			}
			directories = append(directories, snake)
			continue
		}

		var exported strings.Builder
		for word := range strings.SplitSeq(snake, "_") {
			switch word {
			case "api", "http", "https", "id", "url":
				exported.WriteString(strings.ToUpper(word))
			default:
				exported.WriteString(str.UpperFirst(word))
			}
		}
		component = exported.String()
		if !token.IsIdentifier(component) || !token.IsExported(component) {
			return nil, "", "", fmt.Errorf("invalid Go component name %q", component)
		}
		// Derive the filename from the exported identifier so equivalent names
		// compete for the same destination even when invoked concurrently.
		file = str.Snake(component) + ".templ"
	}
	return directories, component, file, nil
}
