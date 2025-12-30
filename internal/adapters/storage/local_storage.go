package storage

import (
	"context"
	"fmt"
	"io"
	"med-doc-backend/internal/core/ports"
	"os"
	"path/filepath"
)

type LocalFileStorage struct {
	BasePath string
}

func NewLocalFileStorage(basePath string) ports.FileStorage {
	// Ensure base path exists
	_ = os.MkdirAll(basePath, 0755)
	return &LocalFileStorage{BasePath: basePath}
}

func (s *LocalFileStorage) Save(ctx context.Context, key string, file io.Reader) error {
	fullPath := filepath.Join(s.BasePath, key)
	
	// Create subdirectories if key contains paths
	dir := filepath.Dir(fullPath)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return fmt.Errorf("failed to create directory: %w", err)
	}

	out, err := os.Create(fullPath)
	if err != nil {
		return fmt.Errorf("failed to create file on disk: %w", err)
	}
	defer out.Close()

	_, err = io.Copy(out, file)
	if err != nil {
		return fmt.Errorf("failed to write file content: %w", err)
	}
	return nil
}

func (s *LocalFileStorage) Get(ctx context.Context, key string) (io.ReadCloser, error) {
	fullPath := filepath.Join(s.BasePath, key)
	return os.Open(fullPath)
}

func (s *LocalFileStorage) Delete(ctx context.Context, key string) error {
	fullPath := filepath.Join(s.BasePath, key)
	return os.Remove(fullPath)
}
