//go:build !embedui

// Package webui provides optional embedded web UI serving.
// When built without the embedui tag, no assets are available.
package webui

import (
	"fmt"
	"io/fs"
	"net/http"
)

// Assets returns nil when built without the embedui tag.
func Assets() fs.FS { return nil }

// HasAssets returns false when built without the embedui tag.
func HasAssets() bool { return false }

// MissingAssetsHandler serves a clear diagnostic page instead of leaving all UI routes as raw 404s.
func MissingAssetsHandler() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.WriteHeader(http.StatusServiceUnavailable)
		_, _ = fmt.Fprintf(w, `<!doctype html>
<html lang="en">
<head>
  <meta charset="utf-8">
  <meta name="viewport" content="width=device-width, initial-scale=1">
  <title>GoClaw UI not embedded</title>
  <style>
    body { font-family: system-ui, sans-serif; margin: 2rem; line-height: 1.5; color: #111827; }
    code, pre { font-family: ui-monospace, SFMono-Regular, Menlo, monospace; background: #f3f4f6; }
    code { padding: .15rem .35rem; border-radius: .25rem; }
    pre { padding: 1rem; border-radius: .5rem; overflow: auto; }
    .box { max-width: 900px; margin: 0 auto; }
  </style>
</head>
<body>
  <div class="box">
    <h1>GoClaw web UI is not embedded in this binary</h1>
    <p>This backend is running, but the web dashboard assets were not built into the binary.</p>
    <p>Use a release built with embedded UI assets, or rebuild from source with:</p>
    <pre>make build-full</pre>
    <p>The plain <code>make build</code> target produces an API-only binary.</p>
    <p>API health is still available at <code>/health</code> and WebSocket RPC at <code>/ws</code>.</p>
  </div>
</body>
</html>`)
	})
}
