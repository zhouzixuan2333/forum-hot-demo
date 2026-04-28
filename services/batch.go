package services

import (
	"errors"

	"forum-hot-demo/models"

	"gorm.io/gorm"
)

type BatchService struct {
	heatSvc *HeatService
}

func NewBatchService(heatSvc *HeatService) *BatchService {
	return &BatchService{heatSvc: heatSvc}
}

type BatchLikeResult struct {
	TopicID  int64  `json:"topic_id"`
	Success  bool   `json:"success"`
	ErrorMsg string `json:"error_msg,omitempty"`
}

func (s *BatchService) BatchLikeTopics(userID int64, topicIDs []int64) []BatchLikeResult {
	results := make([]BatchLikeResult, len(topicIDs))
	successIDs := make([]int64, 0, len(topicIDs))
	err := models.DB.Transaction(func(tx *gorm.DB) error {
		for i, topicID := range topicIDs {
			results[i].TopicID = topicID
			if topicID == 0 {
				results[i].Success = false
				results[i].ErrorMsg = "invalid topic id"
				continue
			}

			var topic models.Topic
			if err := tx.First(&topic, topicID).Error; err != nil {
				if errors.Is(err, gorm.ErrRecordNotFound) {
					results[i].Success = false
					results[i].ErrorMsg = "topic not found"
					continue
				}
				return err
			}

			var count int64
			if err := tx.Model(&models.Like{}).
				Where("user_id = ? AND topic_id = ?", userID, topicID).
				Count(&count).Error; err != nil {
				return err
			}
			if count > 0 {
				results[i].Success = false
				results[i].ErrorMsg = "already liked"
				continue
			}

			like := &models.Like{UserID: userID, TopicID: topicID}
			if err := tx.Create(like).Error; err != nil {
				return err
			}
			if err := s.heatSvc.AddHeatInTx(tx, topicID, 1, "batch_like"); err != nil {
				return err
			}
			results[i].Success = true
			successIDs = append(successIDs, topicID)
		}
		return nil
	})
	if err != nil {
		for i := range results {
			if results[i].TopicID == 0 {
				results[i].TopicID = topicIDs[i]
			}
			if results[i].Success {
				results[i].Success = false
				results[i].ErrorMsg = "batch rolled back"
			} else if results[i].ErrorMsg == "" {
				results[i].ErrorMsg = "batch rolled back"
			}
		}
		return results
	}
	for _, topicID := range successIDs {
		_ = s.heatSvc.SyncHeatToRedis(topicID)
	}
	return results
}
