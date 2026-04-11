package http

import (
	"fmt"

	"github.com/nextlevelbuilder/goclaw/internal/store"
)

// Provider-level embedding settings are used by the memory system, whose
// PostgreSQL schema currently stores fixed vector(1536) embeddings.
func validateProviderEmbeddingSettings(p *store.LLMProviderData) error {
	es := store.ParseEmbeddingSettings(p.Settings)
	if es == nil || !es.Enabled {
		return nil
	}
	if es.Dimensions < 0 {
		return fmt.Errorf("embedding.dimensions must be a positive integer or omitted")
	}
	if es.Dimensions > 0 && es.Dimensions != store.RequiredMemoryEmbeddingDimensions {
		return fmt.Errorf(
			"embedding.dimensions must be %d or omitted because GoClaw memory stores vector(%d)",
			store.RequiredMemoryEmbeddingDimensions,
			store.RequiredMemoryEmbeddingDimensions,
		)
	}
	return nil
}

// Custom provider settings live inside provider.settings JSONB for arbitrary OpenAI-compatible providers.
func validateCustomProviderSettings(p *store.LLMProviderData) error {
	cs := store.ParseCustomProviderSettings(p.Settings)
	if cs == nil {
		return nil
	}
	if cs.API != "openai-completions" {
		return fmt.Errorf("settings.api must be openai-completions")
	}
	for i, m := range cs.Models {
		if m.ID == "" {
			return fmt.Errorf("settings.models[%d].id is required", i)
		}
		if m.ContextWindow < 0 {
			return fmt.Errorf("settings.models[%d].contextWindow must be positive or omitted", i)
		}
		if m.MaxTokens < 0 {
			return fmt.Errorf("settings.models[%d].maxTokens must be positive or omitted", i)
		}
	}
	return nil
}
