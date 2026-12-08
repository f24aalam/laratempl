package resources

import (
	"embed"
	"io/fs"
)

//go:embed views/*.html
var files embed.FS

var Views, _ = fs.Sub(files, "views")
