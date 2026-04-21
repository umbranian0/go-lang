package middleware

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

type testLogger struct {
	entries []string
}

func (l *testLogger) Printf(format string, args ...any) {
	l.entries = append(l.entries, format)
}

func TestChainRejectsUnauthorizedRequest(t *testing.T) {
	handler := Chain(Final("ok"), APIKeyAuth("secret"))
	req := httptest.NewRequest(http.MethodGet, "/secure", nil)
	resp := httptest.NewRecorder()

	handler.ServeHTTP(resp, req)

	if resp.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401, got %d", resp.Code)
	}
}

func TestChainAllowsAuthorizedRequestAndLogs(t *testing.T) {
	logger := &testLogger{}
	handler := Chain(Final("ok"), Logging(logger), APIKeyAuth("secret"))
	req := httptest.NewRequest(http.MethodGet, "/secure", nil)
	req.Header.Set("X-API-Key", "secret")
	resp := httptest.NewRecorder()

	handler.ServeHTTP(resp, req)

	if resp.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", resp.Code)
	}

	if !strings.Contains(resp.Body.String(), "success: ok") {
		t.Fatalf("unexpected body: %s", resp.Body.String())
	}

	if len(logger.entries) != 1 {
		t.Fatalf("expected 1 log entry, got %d", len(logger.entries))
	}
}
