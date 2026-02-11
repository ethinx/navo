package server

import (
	"bytes"
	"io"
	"io/fs"
	"net/http"
	"strings"
)

func NewWebHandler(fsys fs.FS) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet && r.Method != http.MethodHead {
			w.WriteHeader(http.StatusMethodNotAllowed)
			return
		}
		path := strings.TrimPrefix(r.URL.Path, "/")
		if path == "" {
			path = "index.html"
		}
		serveFSFile(w, r, fsys, path)
	})
}

func serveFSFile(w http.ResponseWriter, r *http.Request, fsys fs.FS, name string) {
	file, info, err := openFile(fsys, name)
	if err != nil {
		file, info, err = openFile(fsys, "index.html")
		if err != nil {
			http.NotFound(w, r)
			return
		}
	}
	data, readErr := io.ReadAll(file)
	_ = file.Close()
	if readErr != nil {
		http.Error(w, "failed to read file", http.StatusInternalServerError)
		return
	}
	http.ServeContent(w, r, info.Name(), info.ModTime(), bytes.NewReader(data))
}

func openFile(fsys fs.FS, name string) (fs.File, fs.FileInfo, error) {
	if name == "" {
		return nil, nil, fs.ErrNotExist
	}
	file, err := fsys.Open(name)
	if err != nil {
		return nil, nil, err
	}
	info, err := file.Stat()
	if err != nil {
		_ = file.Close()
		return nil, nil, err
	}
	if info.IsDir() {
		_ = file.Close()
		index := strings.TrimSuffix(name, "/") + "/index.html"
		file, err = fsys.Open(index)
		if err != nil {
			return nil, nil, err
		}
		info, err = file.Stat()
		if err != nil {
			_ = file.Close()
			return nil, nil, err
		}
	}
	return file, info, nil
}
