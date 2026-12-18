package api

import (
	"fmt"
	"io"
	"local-file-transfer/server/internal/config"
	"net/http"
	"os"
	"path/filepath"
)

func uploadHandler(w http.ResponseWriter, r *http.Request, cfg config.Config) {
	r.Body = http.MaxBytesReader(w, r.Body, 2<<30)         //2GB
	if err := r.ParseMultipartForm(32 << 20); err != nil { // 32 MB = memory threshold
		http.Error(w, "invalid upload", http.StatusBadRequest)
		return
	}
	defer r.MultipartForm.RemoveAll()

	folderName := r.FormValue("folder")
	dest, ok := findDestination(cfg.Destinations, folderName)
	if !ok {
		http.Error(w, "Unknown folder", http.StatusNotFound)
		return
	}

	files := r.MultipartForm.File["user_file"]
	if len(files) == 0 {
		http.Error(w, "no files provided", http.StatusBadRequest)
		return
	}

	for _, fh := range files {
		// 4a. open this one file
		src, err := fh.Open()
		if err != nil {
			// couldn't open this file; record/handle the failure
			http.Error(w, "Problem handle single file", http.StatusInternalServerError)
			continue
		}

		// 4b. make a safe filename
		name := filepath.Base(fh.Filename) // strips any "../" or folder parts
		if name == "." || name == ".." || name == "" {
			src.Close()
			http.Error(w, "Invalid file name", http.StatusInternalServerError)
			continue
		}

		// 4c. build the destination path
		target := filepath.Join(dest.Path, name)

		// 4d. create the file on disk
		out, err := os.Create(target) // or OpenFile with O_EXCL to reject duplicates
		if err != nil {
			src.Close()
			http.Error(w, "Failed to create file on disk", http.StatusInternalServerError)
			continue
		}

		// 4e. copy bytes
		_, copyErr := io.Copy(out, src)
		closeErr := out.Close()
		src.Close()

		if copyErr != nil || closeErr != nil {
			os.Remove(target) // don't leave a broken partial file
			http.Error(w, "Failed saving file on disk. Removed partial file.", http.StatusInternalServerError)
			continue
		}

		// 4f. this file succeeded
	}

	fmt.Fprintf(w, "Uploaded Successfully.")

}

func findDestination(destinations []config.Destination, name string) (config.Destination, bool) {
	for _, d := range destinations {
		if d.Name == name {
			return d, true
		}
	}
	return config.Destination{}, false
}
