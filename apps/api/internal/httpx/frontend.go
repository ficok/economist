package httpx

import (
	"fmt"
	"io/fs"
	"net/http"
	"os"
	"path"
	"strings"
)

// Frontend serves a Vite build and falls back to its index for browser routes.
func Frontend(directory string) (http.Handler, error) {
	files := os.DirFS(directory)
	index, err := fs.Stat(files, "index.html")
	if err != nil {
		return nil, fmt.Errorf("open frontend index: %w", err)
	}
	if !index.Mode().IsRegular() {
		return nil, fmt.Errorf("frontend index must be a regular file")
	}

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet && r.Method != http.MethodHead {
			w.Header().Set("Allow", "GET, HEAD")
			w.WriteHeader(http.StatusMethodNotAllowed)
			return
		}

		name := strings.Trim(r.URL.Path, "/")
		if name == "" {
			name = "index.html"
		}
		if !fs.ValidPath(name) || name == "api" || strings.HasPrefix(name, "api/") {
			http.NotFound(w, r)
			return
		}

		file, err := fs.Stat(files, name)
		switch {
		case err == nil && file.Mode().IsRegular():
			http.ServeFileFS(w, r, files, name)
		case strings.HasPrefix(name, "assets/") || path.Ext(name) != "":
			http.NotFound(w, r)
		default:
			http.ServeFileFS(w, r, files, "index.html")
		}
	}), nil
}
