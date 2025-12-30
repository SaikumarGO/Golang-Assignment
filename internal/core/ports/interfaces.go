package ports

import (
	"context"
	"io"
	"med-doc-backend/internal/core/domain"

	"github.com/google/uuid"
)

// DocumentRepository defines how metadata is stored/retrieved
type DocumentRepository interface {
	Create(ctx context.Context, doc *domain.Document) error
	GetByID(ctx context.Context, id uuid.UUID) (*domain.Document, error)
	ListByPatientID(ctx context.Context, patientID string) ([]domain.Document, error)
	Delete(ctx context.Context, id uuid.UUID) error
}

// FileStorage defines how binary files are managed
type FileStorage interface {
	Save(ctx context.Context, key string, file io.Reader) error
	Get(ctx context.Context, key string) (io.ReadCloser, error)
	Delete(ctx context.Context, key string) error
}

// DocumentService defines the business logic
type DocumentService interface {
	Upload(ctx context.Context, patientID, filename string, size int64, file io.Reader) (*domain.Document, error)
	List(ctx context.Context, patientID string) ([]domain.Document, error)
	Download(ctx context.Context, id uuid.UUID) (io.ReadCloser, *domain.Document, error)
	Delete(ctx context.Context, id uuid.UUID) error
}
