package handlers

import (
	"net/http"

	"github.com/labstack/echo/v4"

	"forum-hot-demo/middleware"
	"forum-hot-demo/services"
)

type BatchHandler struct {
	batchSvc *services.BatchService
}

func NewBatchHandler(batchSvc *services.BatchService) *BatchHandler {
	return &BatchHandler{batchSvc: batchSvc}
}

type BatchLikeReq struct {
	TopicIDs []int64 `json:"topic_ids"`
}

func (h *BatchHandler) BatchLike(c echo.Context) error {
	userID := middleware.GetUserID(c)
	var req BatchLikeReq
	if err := c.Bind(&req); err != nil || len(req.TopicIDs) == 0 {
		return badRequest(c, "topic_ids required")
	}
	results := h.batchSvc.BatchLikeTopics(userID, req.TopicIDs)
	return c.JSON(http.StatusOK, results)
}
