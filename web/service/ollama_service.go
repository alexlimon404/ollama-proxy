package service

import (
	"context"
	"net/http"
	"time"

	"ollama-proxy/database"
	"ollama-proxy/database/model"
)

type OllamaServiceSvc struct{}

func (s *OllamaServiceSvc) GetAll() ([]*model.OllamaService, error) {
	var list []*model.OllamaService
	err := database.DB.Order("id asc").Find(&list).Error
	return list, err
}

func (s *OllamaServiceSvc) GetEnabled() ([]*model.OllamaService, error) {
	var list []*model.OllamaService
	err := database.DB.Where("enabled = ?", true).Order("id asc").Find(&list).Error
	return list, err
}

func (s *OllamaServiceSvc) GetByID(id uint) (*model.OllamaService, error) {
	var svc model.OllamaService
	err := database.DB.First(&svc, id).Error
	return &svc, err
}

func (s *OllamaServiceSvc) Create(name, rawURL string, weight int) (*model.OllamaService, error) {
	svc := &model.OllamaService{
		Name:    name,
		URL:     rawURL,
		Enabled: true,
		Weight:  weight,
	}
	err := database.DB.Create(svc).Error
	return svc, err
}

func (s *OllamaServiceSvc) Update(id uint, name, rawURL string, enabled bool, weight int) error {
	return database.DB.Model(&model.OllamaService{}).Where("id = ?", id).Updates(map[string]any{
		"name":    name,
		"url":     rawURL,
		"enabled": enabled,
		"weight":  weight,
	}).Error
}

func (s *OllamaServiceSvc) Delete(id uint) error {
	return database.DB.Delete(&model.OllamaService{}, id).Error
}

// Ping checks whether the Ollama service is reachable.
func (s *OllamaServiceSvc) Ping(rawURL string) bool {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, rawURL, nil)
	if err != nil {
		return false
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return false
	}
	resp.Body.Close()
	return resp.StatusCode < 500
}
