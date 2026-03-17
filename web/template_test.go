package web

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"ollama-proxy/database/model"
	"ollama-proxy/web/service"
)

// TestTemplateRenderer_LogsPageShowsEntries verifies that logs.html renders
// the table rows when log entries are present in the page data.
func TestTemplateRenderer_LogsPageShowsEntries(t *testing.T) {
	renderer := newTemplateRenderer(staticFS)

	svcID := uint(1)
	now := time.Now()
	page := &service.LogPage{
		Total: 2,
		Page:  1,
		Pages: 1,
		Logs: []*model.RequestLog{
			{
				ID:              10,
				OllamaServiceID: &svcID,
				OllamaService:   &model.OllamaService{ID: 1, Name: "local"},
				Method:          "POST",
				Path:            "/api/chat",
				StatusCode:      200,
				DurationMs:      123,
				ClientIP:        "1.2.3.4",
				CreatedAt:       now,
			},
			{
				ID:              11,
				OllamaServiceID: &svcID,
				OllamaService:   &model.OllamaService{ID: 1, Name: "local"},
				Method:          "GET",
				Path:            "/favicon.ico",
				StatusCode:      404,
				DurationMs:      5,
				ClientIP:        "1.2.3.4",
				CreatedAt:       now,
			},
		},
	}

	data := map[string]any{
		"title":    "Request Logs",
		"active":   "logs",
		"user":     &model.User{Username: "admin"},
		"page":     page,
		"filter":   service.LogFilter{},
		"services": []*model.OllamaService{{ID: 1, Name: "local"}},
	}

	w := httptest.NewRecorder()
	render := renderer.Instance("logs.html", data)
	if err := render.Render(w); err != nil {
		t.Fatalf("render error: %v", err)
	}

	body := w.Body.String()

	if w.Code != http.StatusOK {
		t.Errorf("status = %d, want 200", w.Code)
	}
	if !strings.Contains(body, "/api/chat") {
		t.Errorf("body does not contain /api/chat\n---\n%s\n---", truncate(body, 2000))
	}
	if !strings.Contains(body, "/favicon.ico") {
		t.Errorf("body does not contain /favicon.ico")
	}
	if strings.Contains(body, "No logs found") {
		t.Errorf("body shows 'No logs found' even though 2 entries were passed")
	}
	if !strings.Contains(body, "2 total") {
		t.Errorf("body does not show '2 total'")
	}
}

// TestTemplateRenderer_LogsPageEmpty verifies the "No logs found" message when empty.
func TestTemplateRenderer_LogsPageEmpty(t *testing.T) {
	renderer := newTemplateRenderer(staticFS)

	data := map[string]any{
		"title":    "Request Logs",
		"active":   "logs",
		"user":     &model.User{Username: "admin"},
		"page":     &service.LogPage{Total: 0, Page: 1, Pages: 0, Logs: nil},
		"filter":   service.LogFilter{},
		"services": []*model.OllamaService{},
	}

	w := httptest.NewRecorder()
	if err := renderer.Instance("logs.html", data).Render(w); err != nil {
		t.Fatalf("render error: %v", err)
	}

	if !strings.Contains(w.Body.String(), "No logs found") {
		t.Errorf("expected 'No logs found' for empty page")
	}
}

func truncate(s string, n int) string {
	if len(s) <= n {
		return s
	}
	var buf bytes.Buffer
	buf.WriteString(s[:n])
	buf.WriteString("...[truncated]")
	return buf.String()
}
