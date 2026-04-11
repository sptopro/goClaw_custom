package store

import (
	"encoding/json"
	"testing"
)

func TestParseCustomProviderSettings(t *testing.T) {
	raw := json.RawMessage(`{
		"api": "openai-completions",
		"models": [
			{"id": "glm-5", "name": "GLM-5", "contextWindow": 128000, "maxTokens": 8192}
		]
	}`)

	cfg := ParseCustomProviderSettings(raw)
	if cfg == nil {
		t.Fatal("ParseCustomProviderSettings() = nil")
	}
	if cfg.API != "openai-completions" {
		t.Fatalf("API = %q, want openai-completions", cfg.API)
	}
	if got := cfg.DefaultModel(); got != "glm-5" {
		t.Fatalf("DefaultModel() = %q, want glm-5", got)
	}
	if len(cfg.Models) != 1 || cfg.Models[0].Name != "GLM-5" {
		t.Fatalf("unexpected models: %+v", cfg.Models)
	}
}
