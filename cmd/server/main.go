package main

import (
	"fmt"
	"log"
	"net/http"
	"vidcrypt/internal/config"
	"vidcrypt/internal/handler"
	"vidcrypt/internal/job"
	"vidcrypt/internal/model"
	"vidcrypt/internal/storage"
	"vidcrypt/internal/transcoder"

	"github.com/gorilla/mux"
)

func main() {
	cfg, err := config.Load("config/config.yaml")
	if err != nil {
		log.Fatalf("load config: %v", err)
	}

	st, err := storage.NewLocalStorage(cfg.Storage.UploadDir, cfg.Storage.OutputDir)
	if err != nil {
		log.Fatalf("init storage: %v", err)
	}

	store := model.NewVideoStore()
	tc := transcoder.New(cfg, store, st)
	q := job.NewQueue(3, tc)

	uploadHandler := handler.NewUploadHandler(store, st, q)
	sseHandler := handler.NewSSEHandler(store)
	streamHandler := handler.NewStreamHandler(store, st)

	r := mux.NewRouter()
	r.Handle("/upload", uploadHandler).Methods(http.MethodPost)
	r.Handle("/videos/{id}/status", sseHandler).Methods(http.MethodGet)
	r.HandleFunc("/videos/{id}/manifest.m3u8", streamHandler.ServeManifest).Methods(http.MethodGet)
	r.HandleFunc("/videos/{id}/{quality}/index.m3u8", streamHandler.ServeQualityManifest).Methods(http.MethodGet)
	r.HandleFunc("/videos/{id}/{quality}/{chunk}", streamHandler.ServeChunk).Methods(http.MethodGet)

	addr := fmt.Sprintf(":%d", cfg.Server.Port)
	log.Printf("vidcrypt server starting on %s", addr)
	if err := http.ListenAndServe(addr, r); err != nil {
		log.Fatalf("server error: %v", err)
	}
}
