package middleware

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
)

func init() { gin.SetMode(gin.TestMode) }

// newCtx returns a gin.Context backed by a fresh ResponseRecorder.
func newCtx(method, path, body string) (*gin.Context, *httptest.ResponseRecorder) {
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest(method, path, strings.NewReader(body))
	return c, w
}

// ---- BodyWriter tests -------------------------------------------------------

func TestBodyWriter_CapturesUpToCap(t *testing.T) {
	c, w := newCtx(http.MethodGet, "/", "")
	bw := NewBodyWriter(c.Writer, 5)
	c.Writer = bw

	n, err := bw.Write([]byte("hello world"))
	if err != nil {
		t.Fatal(err)
	}
	if n != 11 {
		t.Fatalf("Write returned %d, want 11", n)
	}
	if bw.Captured() != "hello" {
		t.Fatalf("Captured() = %q, want %q", bw.Captured(), "hello")
	}
	if bw.Total() != 11 {
		t.Fatalf("Total() = %d, want 11", bw.Total())
	}
	if w.Body.String() != "hello world" {
		t.Fatalf("underlying body = %q, want %q", w.Body.String(), "hello world")
	}
}

func TestBodyWriter_CapturesAllWhenUnderCap(t *testing.T) {
	c, _ := newCtx(http.MethodGet, "/", "")
	bw := NewBodyWriter(c.Writer, 1024)
	c.Writer = bw

	bw.Write([]byte("hi"))
	if bw.Captured() != "hi" {
		t.Fatalf("Captured() = %q, want %q", bw.Captured(), "hi")
	}
}

func TestBodyWriter_MultipleWrites(t *testing.T) {
	c, _ := newCtx(http.MethodGet, "/", "")
	bw := NewBodyWriter(c.Writer, 7)
	c.Writer = bw

	bw.Write([]byte("foo"))
	bw.Write([]byte("barbaz"))

	if bw.Captured() != "foobarb" {
		t.Fatalf("Captured() = %q, want %q", bw.Captured(), "foobarb")
	}
	if bw.Total() != 9 {
		t.Fatalf("Total() = %d, want 9", bw.Total())
	}
}

// ---- CaptureRequest tests ---------------------------------------------------

func TestCaptureRequest_RestoresFullBody(t *testing.T) {
	payload := strings.Repeat("x", 200)
	c, _ := newCtx(http.MethodPost, "/", payload)

	body, _ := CaptureRequest(c, 10)

	if !strings.HasSuffix(body, "...[truncated]") {
		t.Fatalf("expected truncated log body, got: %q", body)
	}
	if !strings.HasPrefix(body, strings.Repeat("x", 10)) {
		t.Fatalf("logged body should start with 10 x's, got: %q", body)
	}

	// the actual request body must be fully restored
	restored, err := io.ReadAll(c.Request.Body)
	if err != nil {
		t.Fatal(err)
	}
	if len(restored) != 200 {
		t.Fatalf("restored body length = %d, want 200", len(restored))
	}
}

func TestCaptureRequest_NoTruncationWhenSmall(t *testing.T) {
	c, _ := newCtx(http.MethodPost, "/", "hello")

	body, _ := CaptureRequest(c, 1024)
	if body != "hello" {
		t.Fatalf("body = %q, want %q", body, "hello")
	}
}

// ---- BuildLog tests ---------------------------------------------------------

func TestBuildLog_Fields(t *testing.T) {
	c, _ := newCtx(http.MethodPost, "/api/chat", "{}")
	bw := NewBodyWriter(c.Writer, 1024)
	c.Writer = bw

	bw.Write([]byte(`{"result":"ok"}`))

	svcID := uint(42)
	start := time.Now().Add(-50 * time.Millisecond)
	entry := BuildLog(c, bw, svcID, `{"model":"llama"}`, `{"Content-Type":"application/json"}`, start)

	if entry.OllamaServiceID == nil || *entry.OllamaServiceID != 42 {
		t.Fatalf("OllamaServiceID = %v, want 42", entry.OllamaServiceID)
	}
	if entry.Method != http.MethodPost {
		t.Fatalf("Method = %q, want POST", entry.Method)
	}
	if entry.Path != "/api/chat" {
		t.Fatalf("Path = %q, want /api/chat", entry.Path)
	}
	if entry.RequestBody != `{"model":"llama"}` {
		t.Fatalf("RequestBody = %q", entry.RequestBody)
	}
	if entry.ResponseBody != `{"result":"ok"}` {
		t.Fatalf("ResponseBody = %q", entry.ResponseBody)
	}
	if entry.ResponseSize != 15 {
		t.Fatalf("ResponseSize = %d, want 15", entry.ResponseSize)
	}
	if entry.DurationMs < 0 {
		t.Fatalf("DurationMs = %d, should be >= 0", entry.DurationMs)
	}
}
