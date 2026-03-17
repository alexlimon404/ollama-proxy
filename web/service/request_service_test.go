package service

import (
	"testing"

	"ollama-proxy/database"
	"ollama-proxy/database/model"

	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

func initDB(t *testing.T) {
	t.Helper()
	db, err := gorm.Open(sqlite.Open("file:"+t.Name()+"?mode=memory&cache=shared"), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Silent),
	})
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	if err := db.AutoMigrate(&model.User{}, &model.OllamaService{}, &model.RequestLog{}); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	database.DB = db
}

func TestRequestService_SaveAndList(t *testing.T) {
	initDB(t)

	svc := &model.OllamaService{Name: "local", URL: "http://localhost:11434", Enabled: true, Weight: 1}
	database.DB.Create(svc)

	svcID := svc.ID
	entry := &model.RequestLog{
		OllamaServiceID: &svcID,
		Method:          "POST",
		Path:            "/api/chat",
		StatusCode:      200,
		ResponseSize:    42,
	}

	s := &RequestService{}
	s.Create(entry)

	if entry.ID == 0 {
		t.Fatal("entry.ID is 0 after Save — insert failed")
	}

	page, err := s.List(LogFilter{PageSize: 50})
	if err != nil {
		t.Fatalf("List error: %v", err)
	}
	if page.Total != 1 {
		t.Fatalf("Total = %d, want 1", page.Total)
	}
	if len(page.Logs) != 1 {
		t.Fatalf("len(Logs) = %d, want 1", len(page.Logs))
	}
	if page.Logs[0].Path != "/api/chat" {
		t.Errorf("Path = %q, want /api/chat", page.Logs[0].Path)
	}
}

func TestRequestService_ListFilters(t *testing.T) {
	initDB(t)

	svc := &model.OllamaService{Name: "local", URL: "http://localhost:11434", Enabled: true, Weight: 1}
	database.DB.Create(svc)
	svcID := svc.ID

	s := &RequestService{}
	for _, e := range []*model.RequestLog{
		{OllamaServiceID: &svcID, Method: "POST", Path: "/api/chat", StatusCode: 200},
		{OllamaServiceID: &svcID, Method: "GET", Path: "/api/tags", StatusCode: 200},
		{OllamaServiceID: &svcID, Method: "GET", Path: "/favicon.ico", StatusCode: 404},
	} {
		s.Create(e)
	}

	// filter by status
	page, _ := s.List(LogFilter{Status: 404, PageSize: 50})
	if page.Total != 1 {
		t.Errorf("status=404: Total=%d, want 1", page.Total)
	}

	// filter by path
	page, _ = s.List(LogFilter{Path: "/api/", PageSize: 50})
	if page.Total != 2 {
		t.Errorf("path=/api/: Total=%d, want 2", page.Total)
	}

	// filter by service
	page, _ = s.List(LogFilter{ServiceID: svcID, PageSize: 50})
	if page.Total != 3 {
		t.Errorf("service_id=%d: Total=%d, want 3", svcID, page.Total)
	}
}
