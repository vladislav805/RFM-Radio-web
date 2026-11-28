package main

import (
	"embed"
	"io/fs"
	"log"
	"net/http"
	"strings"
	"time"
)

//go:embed public
var site embed.FS

func handler(releases *releaseCache) http.Handler {
	root, err := fs.Sub(site, "public")

	if err != nil {
		panic(err)
	}

	files := http.FileServerFS(root)
	mux := http.NewServeMux()

	mux.HandleFunc("GET /app_version.json", releases.serve)
	mux.HandleFunc("GET /api/releases", releases.serve)
	mux.HandleFunc("GET /", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" && strings.HasSuffix(r.URL.Path, "/") {
			http.NotFound(w, r)
			return
		}
		files.ServeHTTP(w, r)
	})

	return mux
}

func main() {
	releases := &releaseCache{
		client: http.DefaultClient,
		source: "https://api.github.com/repos/vladislav805/RFM-Radio/releases",
	}
	server := &http.Server{
		Addr:              ":8080",
		Handler:           handler(releases),
		ReadHeaderTimeout: 5 * time.Second,
		WriteTimeout:      25 * time.Second,
		IdleTimeout:       60 * time.Second,
	}
	log.Fatal(server.ListenAndServe())
}
