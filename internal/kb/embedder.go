package kb

import "context"

type Embedder interface {
	Embed(ctx context.Context, texts []string) ([][]float32, error)
}

// NoOpEmbedder returns zero embeddings for MVP bootstrapping.
// Replace with a real LLM embedder from internal/llm when available.
type NoOpEmbedder struct{}

func (NoOpEmbedder) Embed(ctx context.Context, texts []string) ([][]float32, error) {
	out := make([][]float32, len(texts))
	for i := range out {
		out[i] = make([]float32, 1536)
	}
	return out, nil
}
