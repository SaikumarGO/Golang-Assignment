package services

import (
	"bytes"
	"context"
	"io"
	"med-doc-backend/internal/core/domain"
	"testing"

	"github.com/google/uuid"
)

// MockRepository implements ports.DocumentRepository
type MockRepository struct {
	CreatedDoc *domain.Document
}

func (m *MockRepository) Create(ctx context.Context, doc *domain.Document) error {
	m.CreatedDoc = doc
	return nil
}

func (m *MockRepository) GetByID(ctx context.Context, id uuid.UUID) (*domain.Document, error) {
	return nil, nil
}
func (m *MockRepository) ListByPatientID(ctx context.Context, patientID string) ([]domain.Document, error) {
	return nil, nil
}
func (m *MockRepository) Delete(ctx context.Context, id uuid.UUID) error { return nil }

// MockStorage implements ports.FileStorage
type MockStorage struct{}

func (m *MockStorage) Save(ctx context.Context, key string, file io.Reader) error { return nil }
func (m *MockStorage) Get(ctx context.Context, key string) (io.ReadCloser, error) { return nil, nil }
func (m *MockStorage) Delete(ctx context.Context, key string) error               { return nil }

func TestUpload_Success(t *testing.T) {
	repo := &MockRepository{}
	storage := &MockStorage{}
	service := NewDocumentService(repo, storage)

	fileContent := []byte("dummy pdf content")
	file := bytes.NewReader(fileContent)

	doc, err := service.Upload(context.Background(), "patient-123", "test.pdf", int64(len(fileContent)), file)

	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}

	if doc == nil {
		t.Fatal("Expected document to be returned")
	}

	if repo.CreatedDoc == nil {
		t.Error("Expected document to be persisted in repository")
	}

	if doc.PatientID != "patient-123" {
		t.Errorf("Expected patient_id to be 'patient-123', got %s", doc.PatientID)
	}
}

func TestUpload_FileSizeLimit(t *testing.T) {
	repo := &MockRepository{}
	storage := &MockStorage{}
	service := NewDocumentService(repo, storage)

	// Simulate large file > 10MB
	largeSize := int64(11 * 1024 * 1024)
	file := bytes.NewReader([]byte{}) // Content doesn't matter for this check as we pass size arg

	_, err := service.Upload(context.Background(), "patient-123", "large.pdf", largeSize, file)

	if err == nil {
		t.Error("Expected error for file > 10MB, got nil")
	}

	if err.Error() != "file size exceeds 10MB limit" {
		t.Errorf("Expected 'file size exceeds 10MB limit' error, got %v", err)
	}
}
