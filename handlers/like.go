package handlers

import (
	"errors"
	"net/http"

	"github.com/labstack/echo/v4"
	"gorm.io/gorm"

	"forum-hot-demo/middleware"
	"forum-hot-demo/models"
	"forum-hot-demo/services"
)

type LikeHandler struct {
	heatSvc *services.HeatService
}

func NewLikeHandler(heatSvc *services.HeatService) *LikeHandler {
	return &LikeHandler{heatSvc: heatSvc}
}

func (h *LikeHandler) LikeTopic(c echo.Context) error {
	userID := middleware.GetUserID(c)
	topicID := parseID(c.Param("id"))
	if topicID == 0 {
		return badRequest(c, "invalid topic id")
	}
	if err := models.DB.Transaction(func(tx *gorm.DB) error {
		var topic models.Topic
		if err := tx.First(&topic, topicID).Error; err != nil {
			return err
		}
		var count int64
		if err := tx.Model(&models.Like{}).
			Where("user_id = ? AND topic_id = ?", userID, topicID).
			Count(&count).Error; err != nil {
			return err
		}
		if count > 0 {
			return echo.NewHTTPError(http.StatusConflict, "already liked this topic")
		}
		like := &models.Like{UserID: userID, TopicID: topicID}
		if err := tx.Create(like).Error; err != nil {
			return err
		}
		return h.heatSvc.AddHeatInTx(tx, topicID, 1, "like")
	}); err != nil {
		if httpErr, ok := err.(*echo.HTTPError); ok {
			return httpErr
		}
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return echo.NewHTTPError(http.StatusNotFound, "topic not found")
		}
		return echo.NewHTTPError(http.StatusInternalServerError, "like failed")
	}
	_ = h.heatSvc.SyncHeatToRedis(topicID)
	return c.JSON(http.StatusCreated, map[string]string{"message": "like success"})
}

func (h *LikeHandler) UnlikeTopic(c echo.Context) error {
	userID := middleware.GetUserID(c)
	topicID := parseID(c.Param("id"))
	if topicID == 0 {
		return badRequest(c, "invalid topic id")
	}
	if err := models.DB.Transaction(func(tx *gorm.DB) error {
		result := tx.Where("user_id = ? AND topic_id = ?", userID, topicID).Delete(&models.Like{})
		if result.Error != nil {
			return result.Error
		}
		if result.RowsAffected == 0 {
			return echo.NewHTTPError(http.StatusNotFound, "like not found")
		}
		return h.heatSvc.AddHeatInTx(tx, topicID, -1, "unlike")
	}); err != nil {
		if httpErr, ok := err.(*echo.HTTPError); ok {
			return httpErr
		}
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return echo.NewHTTPError(http.StatusNotFound, "topic not found")
		}
		return echo.NewHTTPError(http.StatusInternalServerError, "unlike failed")
	}
	_ = h.heatSvc.SyncHeatToRedis(topicID)
	return c.JSON(http.StatusOK, map[string]string{"message": "unlike success"})
}

func (h *LikeHandler) GetUserLikes(c echo.Context) error {
	userID := parseID(c.Param("id"))
	var likes []models.Like
	models.DB.Where("user_id = ?", userID).Find(&likes)
	var topicIDs []int64
	for _, l := range likes {
		topicIDs = append(topicIDs, l.TopicID)
	}
	var topics []models.Topic
	if len(topicIDs) > 0 {
		models.DB.Preload("User").Where("id IN ?", topicIDs).Find(&topics)
	}
	return c.JSON(http.StatusOK, map[string]interface{}{
		"topics": topics,
		"count":  len(topics),
	})
}

func (h *LikeHandler) GetTopicLikeCount(c echo.Context) error {
	topicID := parseID(c.Param("id"))
	var count int64
	models.DB.Model(&models.Like{}).Where("topic_id = ?", topicID).Count(&count)
	return c.JSON(http.StatusOK, map[string]interface{}{"count": count})
}
