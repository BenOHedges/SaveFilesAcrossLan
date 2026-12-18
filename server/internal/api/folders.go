package api

import (
	"encoding/json"
	"local-file-transfer/server/internal/config"
	"log"
	"net/http"
)

type folder struct {
	Name string `json:"name"`
}

func foldersHandler(w http.ResponseWriter, req *http.Request, cfg config.Config) {

	folders := make([]folder, 0, len(cfg.Destinations))

	for _, destination := range cfg.Destinations {
		folders = append(folders, folder{Name: destination.Name})
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(folders); err != nil {
		log.Printf("folders: encode response : %v", err)
	}
}
