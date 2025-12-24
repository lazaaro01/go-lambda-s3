package handler

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"path/filepath"

	"github.com/lazaaro01/file-upload-lambda/internal/storage"
)

type UploadResponse struct {
	Message  string `json:"message"`
	FileName string `json:"file_name"`
	Size     int64  `json:"size"`
}

func Upload(w http.ResponseWriter, r *http.Request) {
	err := r.ParseMultipartForm(10 << 20)
	if err != nil {
		http.Error(w, "invalid multipart form", http.StatusBadRequest)
		return
	}

	file, header, err := r.FormFile("file")
	if err != nil {
		http.Error(w, "file not found", http.StatusBadRequest)
		return
	}
	defer file.Close()

	ext := filepath.Ext(header.Filename)
	if ext != ".csv" && ext != ".txt" {
		http.Error(w, "invalid file type", http.StatusBadRequest)
		return
	}

	data, err := io.ReadAll(file)
	if err != nil {
		http.Error(w, "error reading file", http.StatusInternalServerError)
		return
	}

	store, err := storage.NewMinioStorage()
	if err != nil {
		http.Error(w, "storage error", http.StatusInternalServerError)
		return
	}

	err = store.Upload(context.Background(), header.Filename, data)
	if err != nil {
		http.Error(w, "upload failed", http.StatusInternalServerError)
		return
	}

	response := UploadResponse{
		Message:  "file uploaded successfully",
		FileName: header.Filename,
		Size:     header.Size,
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}