package repository

import (
	"context"
	"med-doc-backend/internal/core/domain"
	"med-doc-backend/internal/core/ports"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type PostgresRepository struct {
	db *gorm.DB
}

func NewPostgresRepository(db *gorm.DB) ports.DocumentRepository {
	return &PostgresRepository{db: db}
}

func (r *PostgresRepository) Create(ctx context.Context, doc *domain.Document) error {
	return r.db.WithContext(ctx).Create(doc).Error
}

func (r *PostgresRepository) GetByID(ctx context.Context, id uuid.UUID) (*domain.Document, error) {
	var doc domain.Document
	err := r.db.WithContext(ctx).First(&doc, "id = ?", id).Error
	if err != nil {
		return nil, err
	}
	return &doc, nil
}

func (r *PostgresRepository) ListByPatientID(ctx context.Context, patientID string) ([]domain.Document, error) {
	var docs []domain.Document
	err := r.db.WithContext(ctx).Where("patient_id = ?", patientID).Find(&docs).Error
	return docs, err
}

func (r *PostgresRepository) Delete(ctx context.Context, id uuid.UUID) error {
	return r.db.WithContext(ctx).Delete(&domain.Document{}, "id = ?", id).Error
}
