package config

import "testing"

func TestCustomProviderSecretsMaskedAndStripped(t *testing.T) {
	cfg := Default()
	cfg.Models.Providers = map[string]CustomProviderConfig{
		"sberGLM5": {
			BaseURL: "https://example.test/v1",
			API:     "openai-completions",
			APIKey:  "secret-token",
			Models:  []CustomModelConfig{{ID: "glm-5"}},
		},
	}

	masked := cfg.MaskedCopy()
	if got := masked.Models.Providers["sberGLM5"].APIKey; got != secretMask {
		t.Fatalf("masked api key = %q, want %q", got, secretMask)
	}

	secrets := cfg.ExtractDBSecrets()
	if got := secrets["models.providers.sberGLM5.api_key"]; got != "secret-token" {
		t.Fatalf("extracted secret = %q, want secret-token", got)
	}

	cfg.StripSecrets()
	if got := cfg.Models.Providers["sberGLM5"].APIKey; got != "" {
		t.Fatalf("api key after StripSecrets = %q, want empty", got)
	}
}

func TestApplyAndStripMaskedCustomProviderSecrets(t *testing.T) {
	cfg := Default()
	cfg.Models.Providers = map[string]CustomProviderConfig{
		"sberGLM5": {
			API:    "openai-completions",
			APIKey: secretMask,
			Models: []CustomModelConfig{{ID: "glm-5"}},
		},
	}

	cfg.ApplyDBSecrets(map[string]string{
		"models.providers.sberGLM5.api_key": "db-secret",
	})
	if got := cfg.Models.Providers["sberGLM5"].APIKey; got != "db-secret" {
		t.Fatalf("api key after ApplyDBSecrets = %q, want db-secret", got)
	}

	cfg.Models.Providers["sberGLM5"] = CustomProviderConfig{
		API:    "openai-completions",
		APIKey: secretMask,
		Models: []CustomModelConfig{{ID: "glm-5"}},
	}
	cfg.StripMaskedSecrets()
	if got := cfg.Models.Providers["sberGLM5"].APIKey; got != "" {
		t.Fatalf("api key after StripMaskedSecrets = %q, want empty", got)
	}
}
