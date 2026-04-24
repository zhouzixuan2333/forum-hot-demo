package services

import (
	"context"
	"fmt"
	"strconv"
	"time"

	"forum-hot-demo/models"

	"github.com/redis/go-redis/v9"
)

type HeatService struct {
	redisClient *redis.Client
}

func NewHeatService(redisClient *redis.Client) *HeatService {
	return &HeatService{redisClient: redisClient}
}

func (s *HeatService) heatKey(topicID int64) string {
	return fmt.Sprintf("topic:%d:heat", topicID)
}

func (s *HeatService) hotListKey() string {
	return "hot:topics"
}

func (s *HeatService) AddHeatAsync(topicID int64, delta int, reason string) {
	go func() {
		logEntry := &models.HeatLog{
			TopicID: topicID,
			Delta:   delta,
			Reason:  reason,
		}
		models.DB.Create(logEntry)
	}()
}

func (s *HeatService) SyncHeatToRedis(topicID int64) error {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	var topic models.Topic
	if err := models.DB.First(&topic, topicID).Error; err != nil {
		return err
	}
	s.redisClient.Set(ctx, s.heatKey(topicID), topic.HeatScore, 0)
	s.redisClient.ZAdd(ctx, s.hotListKey(), redis.Z{Score: float64(topic.HeatScore), Member: topicID})
	return nil
}

func (s *HeatService) GetHotListFromRedis(limit int) ([]models.Topic, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	ids, err := s.redisClient.ZRevRange(ctx, s.hotListKey(), 0, int64(limit-1)).Result()
	if err != nil || len(ids) == 0 {
		return nil, err
	}
	var topics []models.Topic
	for _, idStr := range ids {
		id, _ := strconv.ParseInt(idStr, 10, 64)
		var topic models.Topic
		if err := models.DB.Preload("User").First(&topic, id).Error; err == nil {
			topics = append(topics, topic)
		}
	}
	return topics, nil
}

func (s *HeatService) GetHotListFromDB(limit int) []models.Topic {
	var topics []models.Topic
	models.DB.Preload("User").Order("heat_score DESC").Limit(limit).Find(&topics)
	return topics
}

func (s *HeatService) StartHeatSyncWorker(stopCh <-chan struct{}) {
	ticker := time.NewTicker(5 * time.Second)
	go func() {
		for {
			select {
			case <-ticker.C:
				s.syncAllHeatToRedis()
			case <-stopCh:
				ticker.Stop()
				return
			}
		}
	}()
}

func (s *HeatService) syncAllHeatToRedis() {
	var topics []models.Topic
	models.DB.Find(&topics)
	ctx := context.Background()
	for _, t := range topics {
		s.redisClient.Set(ctx, s.heatKey(t.ID), t.HeatScore, 0)
		s.redisClient.ZAdd(ctx, s.hotListKey(), redis.Z{Score: float64(t.HeatScore), Member: t.ID})
	}
}
