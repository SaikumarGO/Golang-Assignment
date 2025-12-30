package domain

import (
	"time"

	"github.com/google/uuid"
)

// Document represents a medical document file
type Document struct {
	ID        uuid.UUID `gorm:"type:uuid;primary_key;" json:"id"`
	PatientID string    `gorm:"index" json:"patient_id"`
	Filename  string    `json:"filename"`
	Path      string    `json:"-"` // Internal storage path, not exposed
	Size      int64     `json:"size"`
	MimeType  string    `json:"mime_type"`
	CreatedAt time.Time `json:"created_at"`
}
