package web

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"ollama-proxy/config"
	"ollama-proxy/database"
	"ollama-proxy/database/model"
	"ollama-proxy/proxy"
	"ollama-proxy/web/service"

	"github.com/gin-gonic/gin"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

func init() { gin.SetMode(gin.TestMode) }

// initTestDB opens a fresh SQLite in-memory database and runs AutoMigrate.
func initTestDB(t *testing.T) {
	t.Helper()
	// unique DSN per test so databases are isolated
	dsn := "file:" + t.Name() + "?mode=memory&cache=shared"
	db, err := gorm.Open(sqlite.Open(dsn), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Silent),
	})
	if err != nil {
		t.Fatalf("open test db: %v", err)
	}
	if err := db.AutoMigrate(&model.User{}, &model.OllamaService{}, &model.RequestLog{}); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	database.DB = db
}

// TestProxyHandler_SavesLog verifies that a proxied request produces a RequestLog row.
func TestProxyHandler_SavesLog(t *testing.T) {
	initTestDB(t)

	// 1. fake upstream Ollama
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"response":"pong"}`))
	}))
	defer upstream.Close()

	// 2. insert a service record and build balancer
	svc := &model.OllamaService{Name: "test", URL: upstream.URL, Enabled: true, Weight: 1}
	if err := database.DB.Create(svc).Error; err != nil {
		t.Fatalf("create service: %v", err)
	}

	srv := &Server{
		cfg:      &config.Config{MaxBodyLogSize: 65536},
		balancer: proxy.NewBalancer([]*model.OllamaService{svc}),
		reloadCh: make(chan struct{}, 1),
	}

	reqSvc := &service.RequestService{}

	// 3. build a minimal gin engine — no sessions, just the proxy handler
	r := gin.New()
	r.NoRoute(srv.proxyHandler(reqSvc))

	// use a real HTTP test server so the response writer implements CloseNotifier
	ts := httptest.NewServer(r)
	defer ts.Close()

	// 4. fire a request
	resp, err := ts.Client().Post(ts.URL+"/api/chat", "application/json",
		strings.NewReader(`{"model":"llama3","prompt":"hi"}`))
	if err != nil {
		t.Fatalf("request error: %v", err)
	}
	resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status = %d, want 200", resp.StatusCode)
	}

	// 5. Wait for async UpdateResponse to write response fields.
	time.Sleep(100 * time.Millisecond)

	// 6. verify a log row was created and fully populated
	var logs []model.RequestLog
	database.DB.Find(&logs)
	if len(logs) == 0 {
		t.Fatal("no RequestLog rows found — Create was not called")
	}

	log := logs[0]
	t.Logf("log: method=%s path=%s status=%d size=%d duration=%dms body=%q",
		log.Method, log.Path, log.StatusCode, log.ResponseSize, log.DurationMs, log.ResponseBody)

	if log.Method != http.MethodPost {
		t.Errorf("Method = %q, want POST", log.Method)
	}
	if log.Path != "/api/chat" {
		t.Errorf("Path = %q, want /api/chat", log.Path)
	}
	if log.StatusCode != http.StatusOK {
		t.Errorf("StatusCode = %d, want 200", log.StatusCode)
	}
	if log.ResponseBody != `{"response":"pong"}` {
		t.Errorf("ResponseBody = %q, want {\"response\":\"pong\"}", log.ResponseBody)
	}
	if log.OllamaServiceID == nil || *log.OllamaServiceID != svc.ID {
		t.Errorf("OllamaServiceID = %v, want %d", log.OllamaServiceID, svc.ID)
	}
}

// TestProxyHandler_NoServices returns 503 and does not save a log.
func TestProxyHandler_NoServices(t *testing.T) {
	initTestDB(t)

	srv := &Server{
		cfg:      &config.Config{MaxBodyLogSize: 65536},
		balancer: proxy.NewBalancer(nil),
		reloadCh: make(chan struct{}, 1),
	}
	reqSvc := &service.RequestService{}

	r := gin.New()
	r.NoRoute(srv.proxyHandler(reqSvc))

	ts := httptest.NewServer(r)
	defer ts.Close()

	resp, err := ts.Client().Get(ts.URL + "/api/tags")
	if err != nil {
		t.Fatalf("request error: %v", err)
	}
	resp.Body.Close()

	if resp.StatusCode != http.StatusServiceUnavailable {
		t.Fatalf("status = %d, want 503", resp.StatusCode)
	}

	time.Sleep(50 * time.Millisecond)

	var count int64
	database.DB.Model(&model.RequestLog{}).Count(&count)
	if count != 0 {
		t.Errorf("expected 0 logs for no-service case, got %d", count)
	}
}
