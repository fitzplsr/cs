package server

import (
	"embed"
	"mime"
	"net/http"
	"path"
	"strings"
)

//go:embed web-dist
var staticFiles embed.FS

func serveStaticApp(w http.ResponseWriter, r *http.Request) bool {
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		return false
	}
	rel := strings.TrimPrefix(path.Clean(r.URL.Path), "/")
	if rel == "." || rel == "" {
		rel = "index.html"
	}
	data, err := staticFiles.ReadFile("web-dist/" + rel)
	if err != nil {
		if strings.HasPrefix(rel, "assets/") {
			return false
		}
		data, err = staticFiles.ReadFile("web-dist/index.html")
		if err != nil {
			return false
		}
		rel = "index.html"
	}
	if contentType := mime.TypeByExtension(path.Ext(rel)); contentType != "" {
		w.Header().Set("Content-Type", contentType)
	}
	w.WriteHeader(http.StatusOK)
	if r.Method != http.MethodHead {
		_, _ = w.Write(data)
	}
	return true
}
