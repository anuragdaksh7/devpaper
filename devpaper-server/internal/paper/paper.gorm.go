package paper

import (
	"context"
	"devpaper/models"
	"devpaper/repository"

	"github.com/pgvector/pgvector-go"
	"gorm.io/gorm"
)

type GormPaperRepository struct {
	*repository.GormRepository[models.Paper]
}

func NewPaperRepository(db *gorm.DB) *GormPaperRepository {
	return &GormPaperRepository{
		repository.NewGormRepository[models.Paper](db),
	}
}

func (r *GormPaperRepository) UpsertByArxivID(ctx context.Context, arxivID string, paper models.Paper) (models.Paper, error) {
	err := r.DB().WithContext(ctx).Where("arxiv_id = ?", arxivID).FirstOrCreate(paper).Error
	if err != nil {
		return models.Paper{}, err
	}
	return paper, nil
}

func (r *GormPaperRepository) CreateChunk(ctx context.Context, chunk *models.Chunk) (*models.Chunk, error) {
	err := r.DB().WithContext(ctx).Create(&chunk).Error
	if err != nil {
		return nil, err
	}
	return chunk, nil
}

func (r *GormPaperRepository) EmbedChunk(ctx context.Context, chunk *models.Chunk, embedding pgvector.Vector) (*models.Chunk, error) {
	err := r.DB().WithContext(ctx).Model(&chunk).Update("embedding", embedding).Error
	if err != nil {
		return nil, err
	}
	return chunk, nil
}
