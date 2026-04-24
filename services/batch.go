package services

import (
	"forum-hot-demo/models"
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
	tx := models.DB.Begin()
	for i, topicID := range topicIDs {
		var existing models.Like
		err := tx.Where("user_id = ? AND topic_id = ?", userID, topicID).First(&existing).Error
		if err == nil {
			results[i] = BatchLikeResult{TopicID: topicID, Success: false, ErrorMsg: "already liked"}
			continue
		}
		like := &models.Like{UserID: userID, TopicID: topicID}
		if err := tx.Create(like).Error; err != nil {
			results[i] = BatchLikeResult{TopicID: topicID, Success: false, ErrorMsg: "insert failed"}
			tx.Rollback()
			return results
		}
		results[i] = BatchLikeResult{TopicID: topicID, Success: true}
	}
	tx.Commit()
	for _, r := range results {
		if r.Success {
			s.heatSvc.AddHeatAsync(r.TopicID, 1, "like")
		}
	}
	return results
}