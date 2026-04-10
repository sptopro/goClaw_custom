package providers

import "testing"

func TestOpenAIProviderResolveModel_CustomProviderCatalog(t *testing.T) {
	reg := NewInMemoryRegistry()
	reg.Register(ModelSpec{ID: "glm-5", Provider: "sberGLM5", ContextWindow: 128000, MaxTokens: 8192})

	p := NewOpenAIProvider("sberGLM5", "secret", "https://example.test/v1", "glm-5").WithRegistry(reg)

	if got := p.resolveModel("glm-5"); got != "glm-5" {
		t.Fatalf("resolveModel = %q, want glm-5", got)
	}
	if spec := reg.Resolve("sberGLM5", "glm-5"); spec == nil {
		t.Fatal("custom model missing from provider catalog")
	}
}

func TestOpenAIProviderResolveModel_FallbackToOpenAICatalog(t *testing.T) {
	reg := NewInMemoryRegistry()
	p := NewOpenAIProvider("custom", "secret", "https://example.test/v1", "").WithRegistry(reg)

	if got := p.resolveModel("gpt-5.4"); got != "gpt-5.4" {
		t.Fatalf("resolveModel = %q, want gpt-5.4", got)
	}
	if spec := reg.Resolve("openai", "gpt-5.4"); spec == nil {
		t.Fatal("expected fallback OpenAI model catalog to remain available")
	}
}
