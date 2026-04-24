package handlers

import (
	"net/http"
	"strconv"

	"github.com/labstack/echo/v4"

	"forum-hot-demo/services"
)

type HotHandler struct {
	heatSvc *services.HeatService
}

func NewHotHandler(heatSvc *services.HeatService) *HotHandler {
	return &HotHandler{heatSvc: heatSvc}
}

func (h *HotHandler) GetHotList(c echo.Context) error {
	limit, _ := strconv.Atoi(c.QueryParam("limit"))
	if limit < 1 || limit > 100 {
		limit = 10
	}
	topics := h.heatSvc.GetHotListFromDB(limit)
	return c.JSON(http.StatusOK, map[string]interface{}{
		"topics": topics,
		"count":  len(topics),
	})
}
