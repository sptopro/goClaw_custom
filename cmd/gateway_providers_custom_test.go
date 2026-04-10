package cmd

import (
	"testing"

	"github.com/nextlevelbuilder/goclaw/internal/config"
	"github.com/nextlevelbuilder/goclaw/internal/providers"
)

func TestRegisterCustomProviders(t *testing.T) {
	cfg := config.Default()
	cfg.Models.Providers = map[string]config.CustomProviderConfig{
		"sberGLM5": {
			BaseURL: "https://example.test/v1",
			API:     "openai-completions",
			APIKey:  "secret",
			Models: []config.CustomModelConfig{
				{ID: "glm-5", Name: "GLM-5", ContextWindow: 128000, MaxTokens: 8192},
			},
		},
	}

	reg := providers.NewRegistry(nil)
	modelReg := providers.NewInMemoryRegistry()

	registerCustomProviders(reg, cfg, modelReg)

	prov, err := reg.GetForTenant(providers.MasterTenantID, "sberGLM5")
	if err != nil {
		t.Fatalf("provider not registered: %v", err)
	}
	if prov.Name() != "sberGLM5" {
		t.Fatalf("provider name = %q, want sberGLM5", prov.Name())
	}
	if prov.DefaultModel() != "glm-5" {
		t.Fatalf("default model = %q, want glm-5", prov.DefaultModel())
	}

	spec := modelReg.Resolve("sberGLM5", "glm-5")
	if spec == nil {
		t.Fatal("custom model not registered")
	}
	if spec.ContextWindow != 128000 || spec.MaxTokens != 8192 {
		t.Fatalf("unexpected spec: %+v", *spec)
	}
}

func TestRegisterCustomProviders_SkipsUnsupportedAPI(t *testing.T) {
	cfg := config.Default()
	cfg.Models.Providers = map[string]config.CustomProviderConfig{
		"bad": {
			BaseURL: "https://example.test/v1",
			API:     "anthropic-messages",
			APIKey:  "secret",
			Models:  []config.CustomModelConfig{{ID: "x"}},
		},
	}

	reg := providers.NewRegistry(nil)
	modelReg := providers.NewInMemoryRegistry()
	registerCustomProviders(reg, cfg, modelReg)

	if _, err := reg.GetForTenant(providers.MasterTenantID, "bad"); err == nil {
		t.Fatal("unsupported custom provider should not be registered")
	}
	if spec := modelReg.Resolve("bad", "x"); spec != nil {
		t.Fatal("unsupported custom provider models should not be registered")
	}
}
