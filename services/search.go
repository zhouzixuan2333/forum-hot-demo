package services

import (
    "forum-hot-demo/models"
)

type SearchService struct{}

func NewSearchService() *SearchService { return &SearchService{} }

func (s *SearchService) SearchByKeyword(keyword string) ([]models.Topic, error) {
    var topics []models.Topic
    err := models.DB.Preload("User").
        Where("title LIKE ? OR content LIKE ?", "%"+keyword+"%", "%"+keyword+"%").
        Order("heat_score DESC").
        Find(&topics).Error
    return topics, err
}