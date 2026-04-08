package models

import (
	"github.com/google/uuid"
	"github.com/pgvector/pgvector-go"
)

type Chunk struct {
	BaseModel

	PaperID   uuid.UUID `gorm:"index"`
	Content   string
	Embedding pgvector.Vector `gorm:"type:vector(1536)"`

	Paper Paper `gorm:"foreignKey:PaperID;references:ID;constraint:OnDelete:SET NULL;"`
}
