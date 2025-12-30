package services

import (
	"context"
	"fmt"
	"io"
	"med-doc-backend/internal/core/domain"
	"med-doc-backend/internal/core/ports"
	"time"

	"github.com/google/uuid"
)

type DocumentServiceImpl struct {
	repo    ports.DocumentRepository
	storage ports.FileStorage
}

func NewDocumentService(repo ports.DocumentRepository, storage ports.FileStorage) ports.DocumentService {
	return &DocumentServiceImpl{
		repo:    repo,
		storage: storage,
	}
}

func (s *DocumentServiceImpl) Upload(ctx context.Context, patientID, filename string, size int64, file io.Reader) (*domain.Document, error) {
	// 1. Business Validation
	if size > 10*1024*1024 { // 10 MB limit
		return nil, fmt.Errorf("file size exceeds 10MB limit")
	}
	
	// Note: MIME type checking often requires reading the file header (sniffing), 
	// here we rely on the extension or assume the caller passed the right stream.
	// In production, use http.DetectContentType on the first 512 bytes.

	id := uuid.New()
	key := fmt.Sprintf("%s/%s.pdf", patientID, id.String())

	// 2. Save Binary
	if err := s.storage.Save(ctx, key, file); err != nil {
		return nil, fmt.Errorf("failed to save file: %w", err)
	}

	// 3. Save Metadata
	doc := &domain.Document{
		ID:        id,
		PatientID: patientID,
		Filename:  filename,
		Path:      key,
		Size:      size,
		MimeType:  "application/pdf", // Assumed per requirement
		CreatedAt: time.Now(),
	}

	if err := s.repo.Create(ctx, doc); err != nil {
		// Rollback: Delete file if DB fails
		_ = s.storage.Delete(ctx, key)
		return nil, fmt.Errorf("failed to save metadata: %w", err)
	}

	return doc, nil
}

func (s *DocumentServiceImpl) List(ctx context.Context, patientID string) ([]domain.Document, error) {
	return s.repo.ListByPatientID(ctx, patientID)
}

func (s *DocumentServiceImpl) Download(ctx context.Context, id uuid.UUID) (io.ReadCloser, *domain.Document, error) {
	doc, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, nil, fmt.Errorf("document not found: %w", err)
	}

	fileStream, err := s.storage.Get(ctx, doc.Path)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to retrieve file content: %w", err)
	}

	return fileStream, doc, nil
}

func (s *DocumentServiceImpl) Delete(ctx context.Context, id uuid.UUID) error {
	doc, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return fmt.Errorf("document not found")
	}

	// Delete from storage
	if err := s.storage.Delete(ctx, doc.Path); err != nil {
		// Log error but continue to delete metadata? Or fail?
		// For consistency, we try to delete DB record even if file is gone (idempotency)
	}

	return s.repo.Delete(ctx, id)
}
