package storage

import (
	"fmt"
	"os"
	"path/filepath"
)

type LocalStorage struct {
	UploadDir string
	OutputDir string
}

func NewLocalStorage(uploadDir, outputDir string) (*LocalStorage, error) {
	if err := os.MkdirAll(uploadDir, 0755); err != nil {
		return nil, fmt.Errorf("create upload dir: %w", err)
	}
	if err := os.MkdirAll(outputDir, 0755); err != nil {
		return nil, fmt.Errorf("create output dir: %w", err)
	}
	return &LocalStorage{UploadDir: uploadDir, OutputDir: outputDir}, nil
}

func (s *LocalStorage) UploadPath(videoID, filename string) string {
	return filepath.Join(s.UploadDir, videoID+"_"+filename)
}

func (s *LocalStorage) VideoOutputDir(videoID string) string {
	return filepath.Join(s.OutputDir, videoID)
}

func (s *LocalStorage) QualityDir(videoID, quality string) string {
	return filepath.Join(s.OutputDir, videoID, quality)
}

func (s *LocalStorage) EnsureQualityDir(videoID, quality string) error {
	return os.MkdirAll(s.QualityDir(videoID, quality), 0755)
}
