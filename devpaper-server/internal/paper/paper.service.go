package paper

import (
	"context"
	"devpaper/internal/ai"
	"devpaper/logger"
	"devpaper/models"
	"devpaper/utils"
	"encoding/json"
	"time"

	"github.com/pgvector/pgvector-go"
	"go.uber.org/zap"
)

type service struct {
	timeout time.Duration
	repo    PaperRepository
}

func NewService(repo PaperRepository) Service {
	return &service{
		timeout: time.Duration(20) * time.Second,
		repo:    repo,
	}
}

func savePapers(entries []utils.Entry) ([]models.Paper, error) {
	var papers []models.Paper

	for _, e := range entries {
		arxivID := e.ID // you may clean this later

		// convert authors
		var authors []string
		for _, a := range e.Authors {
			authors = append(authors, a.Name)
		}

		authorsJSON, _ := json.Marshal(authors)

		paper := models.Paper{
			ArxivID:  arxivID,
			Title:    e.Title,
			Abstract: e.Summary,
			Authors:  authorsJSON,
			PDFUrl:   extractPDF(e.Links),
		}

		papers = append(papers, paper)
	}

	return papers, nil
}

func (s *service) createChunks(c context.Context, papers []models.Paper) ([]models.Chunk, error) {
	var chunks []models.Chunk

	for _, p := range papers {
		chunk := models.Chunk{
			PaperID: p.ID,
			Content: p.Abstract,
		}

		createChunk, err := s.repo.CreateChunk(c, &chunk)
		if err != nil {
			logger.Logger.Error("create chunk", zap.Error(err))
			return nil, err
		}
		chunks = append(chunks, *createChunk)
	}

	return chunks, nil
}

func extractPDF(links []utils.Link) string {
	for _, l := range links {
		if l.Title == "pdf" || l.Rel == "related" {
			return l.Href
		}
	}
	return ""
}

func (s *service) embedChunks(ctx context.Context, chunks []models.Chunk) error {
	for _, c := range chunks {
		vec, err := ai.GenerateEmbedding(c.Content)
		if err != nil {
			return err
		}

		embedding := pgvector.NewVector(vec)

		s.repo.EmbedChunk(ctx, &c, embedding)
	}
	return nil
}

func (s *service) SavePapers(c context.Context, query string) error {
	entries, err := utils.FetchFromArxiv(query)
	if err != nil {
		logger.Logger.Error("paper repository fetch error", zap.Error(err))
		return err
	}

	papers, err := savePapers(entries)
	if err != nil {
		logger.Logger.Error("paper repository save error", zap.Error(err))
		return err
	}

	var updatedPapers []models.Paper

	for _, paper := range papers {
		savedPaper, err := s.repo.UpsertByArxivID(c, paper.ArxivID, paper)
		if err != nil {
			logger.Logger.Error("paper repository upsert error", zap.Error(err))
		}
		updatedPapers = append(updatedPapers, savedPaper)
	}

	logger.Logger.Info("paper repository saved", zap.Any("papers", updatedPapers))

	chunks, err := s.createChunks(c, papers)
	if err != nil {
		return err
	}

	err = s.embedChunks(c, chunks)
	if err != nil {
		return err
	}

	return nil
}
