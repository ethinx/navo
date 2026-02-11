package server

import (
	"embed"
	"io/fs"
)

//go:embed web/*
var embeddedWeb embed.FS

func EmbeddedWeb() fs.FS {
	fsys, err := fs.Sub(embeddedWeb, "web")
	if err != nil {
		panic(err)
	}
	return fsys
}
