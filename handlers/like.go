package handlers

import (
	"net/http"

	"github.com/labstack/echo/v4"

	"forum-hot-demo/models"
	"forum-hot-demo/middleware"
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
	var existing models.Like
	err := models.DB.Where("user_id = ? AND topic_id = ?", userID, topicID).First(&existing).Error
	if err == nil {
		return echo.NewHTTPError(http.StatusConflict, "already liked this topic")
	}
	like := &models.Like{UserID: userID, TopicID: topicID}
	if err := models.DB.Create(like).Error; err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, "like failed")
	}
	h.heatSvc.AddHeatAsync(topicID, 1, "like")
	return c.JSON(http.StatusCreated, map[string]string{"message": "like success"})
}

func (h *LikeHandler) UnlikeTopic(c echo.Context) error {
	userID := middleware.GetUserID(c)
	topicID := parseID(c.Param("id"))
	result := models.DB.Where("user_id = ? AND topic_id = ?", userID, topicID).Delete(&models.Like{})
	if result.RowsAffected == 0 {
		return echo.NewHTTPError(http.StatusNotFound, "like not found")
	}
	h.heatSvc.AddHeatAsync(topicID, -1, "unlike")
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
