package middleware

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"time"

	"ollama-proxy/database/model"

	"github.com/gin-gonic/gin"
)

// BodyWriter wraps gin.ResponseWriter to capture a limited portion of the response body.
type BodyWriter struct {
	gin.ResponseWriter
	buf      *bytes.Buffer
	captured int64
	total    int64
	cap      int64
}

func NewBodyWriter(w gin.ResponseWriter, cap int64) *BodyWriter {
	return &BodyWriter{ResponseWriter: w, buf: &bytes.Buffer{}, cap: cap}
}

func (bw *BodyWriter) Write(b []byte) (int, error) {
	remaining := bw.cap - bw.captured
	if remaining > 0 {
		chunk := b
		if int64(len(chunk)) > remaining {
			chunk = b[:remaining]
		}
		bw.buf.Write(chunk)
		bw.captured += int64(len(chunk))
	}
	bw.total += int64(len(b))
	return bw.ResponseWriter.Write(b)
}

func (bw *BodyWriter) Captured() string { return bw.buf.String() }
func (bw *BodyWriter) Total() int64     { return bw.total }

// CaptureRequest reads the full request body, restores it for the proxy,
// and returns only up to maxSize bytes for logging.
func CaptureRequest(c *gin.Context, maxSize int64) (body string, headers string) {
	if c.Request.Body != nil {
		data, _ := io.ReadAll(c.Request.Body)
		// restore full body so the reverse proxy forwards it intact
		c.Request.Body = io.NopCloser(bytes.NewBuffer(data))
		// store only up to maxSize bytes in the log
		if int64(len(data)) > maxSize {
			body = string(data[:maxSize]) + " ...[truncated]"
		} else {
			body = string(data)
		}
	}
	headers = headersToJSON(c.Request.Header)
	return
}

// BuildRequestEntry creates a RequestLog populated with request-only fields.
// Call this before proxying so the row appears in the log immediately.
func BuildRequestEntry(c *gin.Context, svcID uint, reqBody, reqHeaders string) *model.RequestLog {
	return &model.RequestLog{
		OllamaServiceID: &svcID,
		Method:          c.Request.Method,
		Path:            c.Request.URL.RequestURI(),
		RequestHeaders:  reqHeaders,
		RequestBody:     reqBody,
		ClientIP:        c.ClientIP(),
		UserAgent:       c.Request.UserAgent(),
	}
}

// FillResponse populates the response fields of an existing entry after proxying.
func FillResponse(entry *model.RequestLog, c *gin.Context, bw *BodyWriter, start time.Time) {
	errMsg := ""
	if len(c.Errors) > 0 {
		errMsg = c.Errors.Last().Error()
	}
	entry.StatusCode = c.Writer.Status()
	entry.ResponseHeaders = headersToJSON(c.Writer.Header())
	entry.ResponseBody = bw.Captured()
	entry.ResponseSize = bw.Total()
	entry.DurationMs = time.Since(start).Milliseconds()
	entry.Error = errMsg
}

// BuildLog is a convenience wrapper: builds a complete log in one call.
// Used in tests and places where two-phase logging isn't needed.
func BuildLog(c *gin.Context, bw *BodyWriter, svcID uint, reqBody, reqHeaders string, start time.Time) *model.RequestLog {
	entry := BuildRequestEntry(c, svcID, reqBody, reqHeaders)
	FillResponse(entry, c, bw, start)
	return entry
}

func headersToJSON(h http.Header) string {
	m := make(map[string]string, len(h))
	for k, v := range h {
		if len(v) > 0 {
			m[k] = v[0]
		}
	}
	b, _ := json.Marshal(m)
	return string(b)
}
