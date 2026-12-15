package web

import (
	"embed"
	"io/fs"
)

//go:embed dist/index.html dist/assets
var content embed.FS

func Files() fs.FS {
	f, err := fs.Sub(content, "dist")
	if err != nil {
		panic(err)
	}
	return f
}
