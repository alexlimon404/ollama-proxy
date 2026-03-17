package service

import (
	"log"
	"time"

	"ollama-proxy/database"
	"ollama-proxy/database/model"
)

type RequestService struct{}

type LogFilter struct {
	Path      string
	ClientIP  string
	Status    int
	ServiceID uint
	From      time.Time
	To        time.Time
	Page      int
	PageSize  int
}

type LogPage struct {
	Logs  []*model.RequestLog
	Total int64
	Page  int
	Pages int
}

// Create inserts a new entry (request fields only). Synchronous — entry.ID is
// set on return so the caller can later call UpdateResponse.
func (s *RequestService) Create(entry *model.RequestLog) {
	if err := database.DB.Create(entry).Error; err != nil {
		log.Printf("[request_log] create error: %v", err)
	}
}

// UpdateResponse writes the response fields back to the existing row.
func (s *RequestService) UpdateResponse(entry *model.RequestLog) {
	if entry.ID == 0 {
		return
	}
	if err := database.DB.Save(entry).Error; err != nil {
		log.Printf("[request_log] update error: %v", err)
	}
}

func (s *RequestService) List(f LogFilter) (*LogPage, error) {
	// build base query without Preload so Count works correctly
	q := database.DB.Model(&model.RequestLog{})

	if f.Path != "" {
		q = q.Where("path LIKE ?", "%"+f.Path+"%")
	}
	if f.ClientIP != "" {
		q = q.Where("client_ip = ?", f.ClientIP)
	}
	if f.Status != 0 {
		q = q.Where("status_code = ?", f.Status)
	}
	if f.ServiceID != 0 {
		q = q.Where("ollama_service_id = ?", f.ServiceID)
	}
	if !f.From.IsZero() {
		q = q.Where("created_at >= ?", f.From)
	}
	if !f.To.IsZero() {
		q = q.Where("created_at <= ?", f.To)
	}

	var total int64
	if err := q.Count(&total).Error; err != nil {
		return nil, err
	}
	if f.Page < 1 {
		f.Page = 1
	}
	if f.PageSize < 1 {
		f.PageSize = 50
	}

	pages := int((total + int64(f.PageSize) - 1) / int64(f.PageSize))
	offset := (f.Page - 1) * f.PageSize

	var logs []*model.RequestLog
	if err := q.Preload("OllamaService").
		Order("id desc").
		Limit(f.PageSize).
		Offset(offset).
		Find(&logs).Error; err != nil {
		return nil, err
	}

	return &LogPage{Logs: logs, Total: total, Page: f.Page, Pages: pages}, nil
}

func (s *RequestService) GetByID(id uint) (*model.RequestLog, error) {
	var entry model.RequestLog
	err := database.DB.Preload("OllamaService").First(&entry, id).Error
	return &entry, err
}

type DashboardStats struct {
	TotalRequests  int64
	AvgDurationMs  float64
	ErrorCount     int64
	RecentRPS      float64
	TopPaths       []PathStat
	StatusCounts   []StatusStat
	HourlyRequests []HourlyStat
}

type PathStat struct {
	Path  string
	Count int64
}

type StatusStat struct {
	Status int
	Count  int64
}

type HourlyStat struct {
	Hour  string
	Count int64
}

func (s *RequestService) GetDashboardStats() (*DashboardStats, error) {
	stats := &DashboardStats{}

	if err := database.DB.Model(&model.RequestLog{}).Count(&stats.TotalRequests).Error; err != nil {
		return nil, err
	}

	if err := database.DB.Model(&model.RequestLog{}).
		Select("COALESCE(AVG(duration_ms), 0)").
		Scan(&stats.AvgDurationMs).Error; err != nil {
		return nil, err
	}

	if err := database.DB.Model(&model.RequestLog{}).
		Where("error != ''").
		Count(&stats.ErrorCount).Error; err != nil {
		return nil, err
	}

	// RPS over the last 60 seconds
	var recentCount int64
	if err := database.DB.Model(&model.RequestLog{}).
		Where("created_at >= ?", time.Now().Add(-60*time.Second)).
		Count(&recentCount).Error; err != nil {
		return nil, err
	}
	stats.RecentRPS = float64(recentCount) / 60.0

	// top 10 paths
	if err := database.DB.Model(&model.RequestLog{}).
		Select("path, count(*) as count").
		Group("path").
		Order("count desc").
		Limit(10).
		Scan(&stats.TopPaths).Error; err != nil {
		return nil, err
	}

	// status code distribution
	if err := database.DB.Model(&model.RequestLog{}).
		Select("status_code as status, count(*) as count").
		Group("status_code").
		Order("count desc").
		Scan(&stats.StatusCounts).Error; err != nil {
		return nil, err
	}

	// requests per hour for last 24h — driver-aware date truncation
	hourExpr := hourTruncExpr()
	if err := database.DB.Model(&model.RequestLog{}).
		Select(hourExpr+" as hour, count(*) as count").
		Where("created_at >= ?", time.Now().Add(-24*time.Hour)).
		Group("hour").
		Order("hour asc").
		Scan(&stats.HourlyRequests).Error; err != nil {
		return nil, err
	}

	return stats, nil
}

// hourTruncExpr returns a SQL expression that truncates created_at to the hour,
// compatible with both SQLite and PostgreSQL.
func hourTruncExpr() string {
	switch database.DB.Dialector.Name() {
	case "postgres":
		return "TO_CHAR(DATE_TRUNC('hour', created_at), 'YYYY-MM-DD HH24:00')"
	default: // sqlite
		return "strftime('%Y-%m-%d %H:00', created_at)"
	}
}
