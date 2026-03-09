package handler

import (
	"encoding/json"
	"io"
	"net/http"
	"os"
	"vidcrypt/internal/job"
	"vidcrypt/internal/model"
	"vidcrypt/internal/storage"

	"github.com/google/uuid"
)

type UploadHandler struct {
	store   *model.VideoStore
	storage *storage.LocalStorage
	queue   *job.Queue
}

func NewUploadHandler(store *model.VideoStore, st *storage.LocalStorage, q *job.Queue) *UploadHandler {
	return &UploadHandler{store: store, storage: st, queue: q}
}

func (h *UploadHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// 500 MB max
	if err := r.ParseMultipartForm(500 << 20); err != nil {
		http.Error(w, "parse form: "+err.Error(), http.StatusBadRequest)
		return
	}

	file, header, err := r.FormFile("video")
	if err != nil {
		http.Error(w, "missing video field: "+err.Error(), http.StatusBadRequest)
		return
	}
	defer file.Close()

	videoID := uuid.New().String()
	destPath := h.storage.UploadPath(videoID, header.Filename)

	dest, err := os.Create(destPath)
	if err != nil {
		http.Error(w, "create file: "+err.Error(), http.StatusInternalServerError)
		return
	}
	defer dest.Close()

	if _, err := io.Copy(dest, file); err != nil {
		http.Error(w, "save file: "+err.Error(), http.StatusInternalServerError)
		return
	}

	video := &model.Video{
		ID:       videoID,
		Filename: header.Filename,
		Status:   model.StatusUploaded,
	}
	h.store.Save(video)

	h.store.Publish(videoID, model.SSEEvent{Stage: "uploaded", Overall: 0})

	h.queue.Enqueue(job.Job{VideoID: videoID, InputPath: destPath})

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusAccepted)
	json.NewEncoder(w).Encode(map[string]string{"video_id": videoID})
}
