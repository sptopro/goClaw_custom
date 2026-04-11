# GoClaw Custom Providers MVP Release Notes

## Release
- Name: GoClaw Custom Providers MVP
- Version: v0.1.0-mvp
- Platform: linux-amd64

## Included
- `goclaw` static binary
- `FORK_NOTES.md`
- `README.md`

## Main change
This fork adds **config-defined custom model providers** via:

```json
models.providers.<name>
```

MVP currently supports:
- `api: "openai-completions"`

Example use case:
- custom provider like `sberGLM5`
- OpenAI-compatible backend
- static model catalog from config

## Example config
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

## Files to attach in GitHub Release
- `releases/goclaw-mvp-v0.1.0-mvp-linux-amd64.tar.gz`
- `releases/goclaw-mvp-v0.1.0-mvp-linux-amd64.sha256`

## Recommended GitHub Release title
`GoClaw Custom Providers MVP v0.1.0`

## Recommended tag
`mvp-custom-providers-v0.1.0`
