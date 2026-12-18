package api

import (
	"local-file-transfer/server/internal/config"
	"local-file-transfer/server/internal/static"
	"net/http"
)

func NewRouter(cfg config.Config) http.Handler {
	mux := http.NewServeMux()

	//HTML
	mux.HandleFunc("GET /", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Write(static.IndexHTML)

	})

	//API
	mux.HandleFunc("GET /api/health", healthHandler)
	mux.HandleFunc("GET /api/folders", func(w http.ResponseWriter, r *http.Request) {
		foldersHandler(w, r, cfg)
	})
	mux.HandleFunc("POST /api/upload", func(w http.ResponseWriter, r *http.Request) {
		uploadHandler(w, r, cfg)
	})

	return mux
}
