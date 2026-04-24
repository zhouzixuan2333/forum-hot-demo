package services

import "forum-hot-demo/models"

type HeatService struct{}

func NewHeatService() *HeatService {
    return &HeatService{}
}

func (s *HeatService) AddHeatAsync(topicID int64, delta int, reason string) {}

func (s *HeatService) GetHotListFromDB(limit int) []models.Topic {
	var topics []models.Topic
	models.DB.Order("heat_score DESC").Limit(limit).Find(&topics)
	return topics
}