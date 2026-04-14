//go:build !embedui

package webui

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestMissingAssetsHandlerServesDiagnosticPage(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	rr := httptest.NewRecorder()

	MissingAssetsHandler().ServeHTTP(rr, req)

	if rr.Code != http.StatusServiceUnavailable {
		t.Fatalf("status = %d, want %d", rr.Code, http.StatusServiceUnavailable)
	}
	body := rr.Body.String()
	if !strings.Contains(body, "GoClaw web UI is not embedded") {
		t.Fatalf("body missing diagnostic message: %s", body)
	}
	if !strings.Contains(body, "make build-full") {
		t.Fatalf("body missing rebuild hint: %s", body)
	}
}
