package main

import (
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"strings"

	"github.com/ethinx/navo/internal/config"
	"github.com/ethinx/navo/internal/server"
	"github.com/ethinx/navo/internal/store"
)

func main() {
	addr := flag.String("addr", ":8080", "listen address")
	webDir := flag.String("web-dir", "", "serve frontend assets from this directory")
	flag.Parse()

	root, err := dataRoot()
	if err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}

	apiHandler := server.NewHandler(store.New(root))
	webHandler := server.NewWebHandler(server.EmbeddedWeb())
	if strings.TrimSpace(*webDir) != "" {
		info, err := os.Stat(*webDir)
		if err != nil {
			fmt.Fprintln(os.Stderr, "error:", err)
			os.Exit(1)
		}
		if !info.IsDir() {
			fmt.Fprintln(os.Stderr, "error: web-dir is not a directory")
			os.Exit(1)
		}
		webHandler = server.NewWebHandler(os.DirFS(*webDir))
	}
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasPrefix(r.URL.Path, "/api/v1") {
			apiHandler.ServeHTTP(w, r)
			return
		}
		webHandler.ServeHTTP(w, r)
	})

	log.Printf("navo server listening on %s", *addr)
	if err := http.ListenAndServe(*addr, handler); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}

func dataRoot() (string, error) {
	cfg, err := config.Load()
	if err != nil {
		return "", err
	}
	return config.DataDir(cfg)
}
