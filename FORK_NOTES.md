# goClaw_custom — Fork Notes

This fork is based on upstream GoClaw and adds **config-defined custom model providers**.

## Fork Goal

Allow arbitrary providers to be declared in config under:

```json
{
  "models": {
    "providers": {
      "<providerName>": {
        "baseUrl": "...",
        "api": "openai-completions",
        "apiKey": "...",
        "models": [
          {
            "id": "...",
            "name": "...",
            "contextWindow": 32768,
            "maxTokens": 8192
          }
        ]
      }
    }
  }
}
```

Primary target example:
- `sberGLM5`
- OpenAI-compatible backend
- static model catalog from config

---

## What This Fork Adds

### 1. Config-defined custom providers
New config path:

```json
models.providers.<name>
```

Supported fields:
- `baseUrl`
- `api`
- `apiKey`
- `models[]`

### 2. MVP protocol support
Currently supported:
- `api: "openai-completions"`

Implementation uses the existing OpenAI-compatible provider transport.

### 3. Runtime provider registration
Custom providers are registered at startup into the runtime provider registry.

### 4. Model registry integration
Custom models declared in config are registered into GoClaw's model registry so they can carry:
- `id`
- `contextWindow`
- `maxTokens`

### 5. Arbitrary provider-name model resolution
Model lookup was adjusted so custom providers such as `sberGLM5` resolve model specs under their own namespace, not only under the built-in `openai` namespace.

### 6. Secret handling for custom provider API keys
`models.providers.<name>.apiKey` is now covered by:
- masked config copies
- strip secrets
- strip masked secrets
- extract/apply DB secrets

---

## Example

```json
{
  "agents": {
    "defaults": {
      "provider": "sberGLM5",
      "model": "zai/glm5"
    }
  },
  "models": {
    "providers": {
      "sberGLM5": {
        "baseUrl": "http://127.0.0.1:9000/sberGLM5/v1",
        "api": "openai-completions",
        "apiKey": "dummy",
        "models": [
          {
            "id": "zai/glm5",
            "name": "glm5",
            "contextWindow": 32768,
            "maxTokens": 8192
          }
        ]
      }
    }
  }
}
```

---

## Current MVP Limits

This fork intentionally does **not** yet add:
- DB CRUD for custom config providers
- dashboard management for `models.providers.*`
- full API exposure of config-only providers through DB-backed `/v1/providers/{id}` flows
- non-OpenAI protocol support beyond `openai-completions`

So this is currently a **config/runtime feature**, not a full provider-management UI feature.

---

## Patch Summary

Main touched areas:
- `internal/config/config.go`
- `internal/config/config_secrets.go`
- `cmd/gateway.go`
- `cmd/gateway_providers.go`
- `internal/providers/openai_config.go`

Tests added for:
- config parsing
- custom provider registration
- custom provider secret handling
- custom model resolution

---

## Upstream Base

Upstream project:
- `https://github.com/nextlevelbuilder/goclaw`

This fork repository:
- `https://github.com/sptopro/goClaw_custom`

Recommended branch for this work:
- `custom-providers`
