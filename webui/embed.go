// Package webui holds the built web interface.
package webui

import (
	"embed"
	"io/fs"
	"net/http"
	"strings"
)

// "npm run build" creates dist, it must exist before "go build". "all:" also
// takes files whose names start with "_" or ".".
//
//go:embed all:dist
var dist embed.FS

// Handler serves the files of dist.
func Handler() (http.Handler, error) {
	files, err := fs.Sub(dist, "dist")
	if err != nil {
		return nil, err
	}
	server := http.FileServerFS(files)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Vite puts a hash of the content into the names in assets, so those
		// files never change. Everything else is requested again each time, and a
		// new version is visible without clearing the browser cache.
		cache := "no-cache"
		if strings.HasPrefix(r.URL.Path, "/assets/") {
			cache = "public, max-age=31536000, immutable"
		}
		w.Header().Set("Cache-Control", cache)
		server.ServeHTTP(w, r)
	}), nil
}
