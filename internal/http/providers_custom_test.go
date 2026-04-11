package http

import (
	"encoding/json"
	"testing"

	"github.com/google/uuid"
	"github.com/nextlevelbuilder/goclaw/internal/providers"
	"github.com/nextlevelbuilder/goclaw/internal/store"
)

func TestProvidersHandlerRegisterInMemory_CustomProviderModels(t *testing.T) {
	reg := providers.NewRegistry(nil)
	modelReg := providers.NewInMemoryRegistry()
	h := NewProvidersHandler(nil, nil, reg, "")
	h.SetModelRegistry(modelReg)

	p := &store.LLMProviderData{
		BaseModel:    store.BaseModel{ID: uuid.New()},
		Name:         "sber-glm5",
		ProviderType: store.ProviderOpenAICompat,
		APIBase:      "https://example.test/v1",
		APIKey:       "secret",
		Enabled:      true,
		Settings: json.RawMessage(`{
			"api": "openai-completions",
			"models": [
				{"id":"glm-5","name":"GLM-5","contextWindow":128000,"maxTokens":8192}
			]
		}`),
	}

	h.registerInMemory(p)

	prov, err := reg.GetForTenant(p.TenantID, p.Name)
	if err != nil {
		t.Fatalf("GetForTenant() error = %v", err)
	}
	if prov.DefaultModel() != "glm-5" {
		t.Fatalf("DefaultModel() = %q, want glm-5", prov.DefaultModel())
	}
	if spec := modelReg.Resolve("sber-glm5", "glm-5"); spec == nil {
		t.Fatal("custom provider model was not registered in model registry")
	}
}
