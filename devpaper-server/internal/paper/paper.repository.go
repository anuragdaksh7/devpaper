package paper

import (
	"context"
	"devpaper/models"
	"devpaper/repository"

	"github.com/pgvector/pgvector-go"
)

type PaperRepository interface {
	repository.Repository[models.Paper]

	UpsertByArxivID(ctx context.Context, arxivID string, papers models.Paper) (models.Paper, error)
	CreateChunk(ctx context.Context, chunk *models.Chunk) (*models.Chunk, error)
	EmbedChunk(ctx context.Context, chunk *models.Chunk, embedding pgvector.Vector) (*models.Chunk, error)
}
