package handler

import (
	"encoding/json"
	"fmt"
	"net/http"
	"vidcrypt/internal/model"

	"github.com/gorilla/mux"
)

type SSEHandler struct {
	store *model.VideoStore
}

func NewSSEHandler(store *model.VideoStore) *SSEHandler {
	return &SSEHandler{store: store}
}

func (h *SSEHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	videoID := vars["id"]

	if _, ok := h.store.Get(videoID); !ok {
		http.Error(w, "video not found", http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")
	w.Header().Set("Access-Control-Allow-Origin", "*")

	flusher, ok := w.(http.Flusher)
	if !ok {
		http.Error(w, "streaming not supported", http.StatusInternalServerError)
		return
	}

	ch := h.store.Subscribe(videoID)
	defer h.store.Unsubscribe(videoID, ch)

	ctx := r.Context()
	for {
		select {
		case <-ctx.Done():
			return
		case event, ok := <-ch:
			if !ok {
				return
			}
			data, _ := json.Marshal(event)
			fmt.Fprintf(w, "event: status\ndata: %s\n\n", data)
			flusher.Flush()

			if event.Stage == "completed" || event.Stage == "failed" {
				return
			}
		}
	}
}
