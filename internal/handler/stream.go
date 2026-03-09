package handler

import (
	"net/http"
	"path/filepath"
	"vidcrypt/internal/model"
	"vidcrypt/internal/storage"

	"github.com/gorilla/mux"
)

type StreamHandler struct {
	store   *model.VideoStore
	storage *storage.LocalStorage
}

func NewStreamHandler(store *model.VideoStore, st *storage.LocalStorage) *StreamHandler {
	return &StreamHandler{store: store, storage: st}
}

// ServeManifest serves the master m3u8 manifest
func (h *StreamHandler) ServeManifest(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	videoID := vars["id"]

	if _, ok := h.store.Get(videoID); !ok {
		http.Error(w, "video not found", http.StatusNotFound)
		return
	}

	manifestPath := filepath.Join(h.storage.VideoOutputDir(videoID), "manifest.m3u8")
	w.Header().Set("Content-Type", "application/vnd.apple.mpegurl")
	w.Header().Set("Access-Control-Allow-Origin", "*")
	http.ServeFile(w, r, manifestPath)
}

// ServeQualityManifest serves the per-quality index.m3u8
func (h *StreamHandler) ServeQualityManifest(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	videoID := vars["id"]
	quality := vars["quality"]

	manifestPath := filepath.Join(h.storage.QualityDir(videoID, quality), "index.m3u8")
	w.Header().Set("Content-Type", "application/vnd.apple.mpegurl")
	w.Header().Set("Access-Control-Allow-Origin", "*")
	http.ServeFile(w, r, manifestPath)
}

// ServeChunk serves individual .ts segment files
func (h *StreamHandler) ServeChunk(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	videoID := vars["id"]
	quality := vars["quality"]
	chunk := vars["chunk"]

	chunkPath := filepath.Join(h.storage.QualityDir(videoID, quality), chunk)
	w.Header().Set("Content-Type", "video/MP2T")
	w.Header().Set("Access-Control-Allow-Origin", "*")
	http.ServeFile(w, r, chunkPath)
}
