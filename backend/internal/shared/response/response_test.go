package response

import (
	"bytes"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
)

func TestInternalErrorLogsStructuredAndHidesDetails(t *testing.T) {
	gin.SetMode(gin.TestMode)

	origLogger := slog.Default()
	t.Cleanup(func() { slog.SetDefault(origLogger) })

	var logBuf bytes.Buffer
	slog.SetDefault(slog.New(slog.NewJSONHandler(&logBuf, nil)))

	r := gin.New()
	r.GET("/api/boom", func(c *gin.Context) {
		c.Set("request_id", "req-test-123")
		InternalError(c, "An unexpected error occurred", errors.New("pq: secret db detail"))
	})

	w := httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/api/boom", nil))

	if w.Code != http.StatusInternalServerError {
		t.Fatalf("expected status 500, got %d", w.Code)
	}
	if strings.Contains(w.Body.String(), "secret db detail") {
		t.Fatalf("response leaked internal error details: %s", w.Body.String())
	}

	var resp map[string]ErrorPayload
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("invalid JSON response: %v", err)
	}
	if resp["error"].Code != "INTERNAL_ERROR" || resp["error"].Message != "An unexpected error occurred" {
		t.Fatalf("unexpected error payload: %+v", resp["error"])
	}

	var logEntry map[string]any
	if err := json.Unmarshal(bytes.TrimSpace(logBuf.Bytes()), &logEntry); err != nil {
		t.Fatalf("invalid JSON log line: %v raw=%q", err, logBuf.String())
	}
	if logEntry["msg"] != "internal_error" ||
		logEntry["request_id"] != "req-test-123" ||
		logEntry["method"] != "GET" ||
		logEntry["path"] != "/api/boom" ||
		logEntry["public_msg"] != "An unexpected error occurred" ||
		logEntry["error"] != "pq: secret db detail" {
		t.Fatalf("unexpected log entry: %#v", logEntry)
	}
}
