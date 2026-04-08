package ai

import (
	"context"

	"github.com/google/generative-ai-go/genai"
	"google.golang.org/api/option"
)

type GenAIClient struct {
	client *genai.Client
	model  *genai.GenerativeModel
}

func NewGenAIClient(ctx context.Context, apiKey string) (*GenAIClient, error) {
	client, err := genai.NewClient(ctx, option.WithAPIKey(apiKey))
	if err != nil {
		return nil, err
	}

	model := client.GenerativeModel("gemini-2.5-flash")
	model.ResponseMIMEType = "application/json"

	return &GenAIClient{client: client, model: model}, nil
}

func (c *GenAIClient) Close() {
	c.client.Close()
}

func GenerateEmbedding(text string) ([]float32, error) {
	// pseudo (replace with real API call)
	return []float32{}, nil
}
