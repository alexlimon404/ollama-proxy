package model

import "time"

// User — admin panel user
type User struct {
	ID        uint      `gorm:"primaryKey;autoIncrement" json:"id"`
	Username  string    `gorm:"uniqueIndex;size:64;not null" json:"username"`
	Password  string    `gorm:"size:256;not null" json:"-"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// OllamaService — registered Ollama backend instance
type OllamaService struct {
	ID        uint      `gorm:"primaryKey;autoIncrement" json:"id"`
	Name      string    `gorm:"size:128;not null" json:"name"`
	URL       string    `gorm:"size:512;not null" json:"url"`
	Enabled   bool      `gorm:"default:true" json:"enabled"`
	Weight    int       `gorm:"default:1" json:"weight"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// RequestLog — log of every proxied request
type RequestLog struct {
	ID              uint           `gorm:"primaryKey;autoIncrement" json:"id"`
	OllamaServiceID *uint          `gorm:"index" json:"ollama_service_id"`
	OllamaService   *OllamaService `gorm:"foreignKey:OllamaServiceID" json:"ollama_service,omitempty"`

	// Request
	Method         string `gorm:"size:16" json:"method"`
	Path           string `gorm:"size:2048" json:"path"`
	RequestHeaders string `gorm:"type:text" json:"request_headers"`
	RequestBody    string `gorm:"type:text" json:"request_body"`
	ClientIP       string `gorm:"size:64;index" json:"client_ip"`
	UserAgent      string `gorm:"size:512" json:"user_agent"`

	// Response
	StatusCode      int    `gorm:"index" json:"status_code"`
	ResponseHeaders string `gorm:"type:text" json:"response_headers"`
	ResponseBody    string `gorm:"type:text" json:"response_body"`
	ResponseSize    int64  `json:"response_size"`

	// Timing
	DurationMs int64     `gorm:"index" json:"duration_ms"`
	CreatedAt  time.Time `gorm:"index" json:"created_at"`

	// Error
	Error string `gorm:"size:1024" json:"error"`
}
