package handlers

import (
	"net/http"
	"strconv"

	"github.com/labstack/echo/v4"

	"forum-hot-demo/middleware"
	"forum-hot-demo/models"
	"forum-hot-demo/services"
	"gorm.io/gorm"
)

type TopicHandler struct {
	heatSvc *services.HeatService
}

func NewTopicHandler(heatSvc *services.HeatService) *TopicHandler {
	return &TopicHandler{heatSvc: heatSvc}
}

type CreateTopicReq struct {
	Title   string `json:"title"`
	Content string `json:"content"`
}

func (h *TopicHandler) CreateTopic(c echo.Context) error {
	userID := middleware.GetUserID(c)
	var req CreateTopicReq
	if err := c.Bind(&req); err != nil || req.Title == "" {
		return badRequest(c, "title required")
	}
	topic := &models.Topic{
		UserID:    userID,
		Title:     req.Title,
		Content:   req.Content,
		HeatScore: 0,
	}
	if err := models.DB.Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(topic).Error; err != nil {
			return err
		}
		return h.heatSvc.AddHeatInTx(tx, topic.ID, 5, "publish")
	}); err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, "create topic error")
	}
	if err := h.heatSvc.SyncHeatToRedis(topic.ID); err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, "update heat error")
	}
	topic.HeatScore = 5
	var user models.User
	models.DB.First(&user, userID)
	topic.User = user
	return c.JSON(http.StatusCreated, topic)
}

func (h *TopicHandler) ListTopics(c echo.Context) error {
	page, _ := strconv.Atoi(c.QueryParam("page"))
	size, _ := strconv.Atoi(c.QueryParam("size"))
	if page < 1 {
		page = 1
	}
	if size < 1 || size > 100 {
		size = 10
	}
	offset := (page - 1) * size
	var topics []models.Topic
	var total int64
	models.DB.Model(&models.Topic{}).Count(&total)
	models.DB.Preload("User").Order("created_at DESC").Offset(offset).Limit(size).Find(&topics)
	return c.JSON(http.StatusOK, map[string]interface{}{
		"topics": topics,
		"total":  total,
		"page":   page,
		"size":   size,
	})
}

func (h *TopicHandler) GetTopic(c echo.Context) error {
	id := parseID(c.Param("id"))
	var topic models.Topic
	if err := models.DB.Preload("User").First(&topic, id).Error; err != nil {
		return echo.NewHTTPError(http.StatusNotFound, "topic not found")
	}
	return c.JSON(http.StatusOK, topic)
}

func (h *TopicHandler) SearchTopics(c echo.Context) error {
	q := c.QueryParam("q")
	if q == "" {
		return badRequest(c, "q parameter required")
	}
	var topics []models.Topic
	models.DB.Preload("User").
		Where("title LIKE ? OR content LIKE ?", "%"+q+"%", "%"+q+"%").
		Order("heat_score DESC").
		Find(&topics)
	return c.JSON(http.StatusOK, map[string]interface{}{
		"topics": topics,
		"count":  len(topics),
	})
}
