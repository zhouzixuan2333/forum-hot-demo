package handlers

import (
    "net/http"
    "github.com/labstack/echo/v4"

    "forum-hot-demo/models"
    "forum-hot-demo/middleware"
)

type UserHandler struct{}

func NewUserHandler() *UserHandler { return &UserHandler{} }

func (h *UserHandler) GetUser(c echo.Context) error {
    var user models.User
    id := parseID(c.Param("id"))
    if id == 0 {
        return badRequest(c, "invalid id")
    }
    if err := models.DB.First(&user, id).Error; err != nil {
        return echo.NewHTTPError(http.StatusNotFound, "user not found")
    }
    return c.JSON(http.StatusOK, map[string]interface{}{
        "id":       user.ID,
        "username": user.Username,
        "nickname": user.Nickname,
        "avatar":   user.Avatar,
    })
}

type UpdateUserReq struct {
    Nickname string `json:"nickname"`
    Avatar   string `json:"avatar"`
}

func (h *UserHandler) UpdateUser(c echo.Context) error {
    userID := middleware.GetUserID(c)
    targetID := parseID(c.Param("id"))
    if targetID != userID {
        return echo.NewHTTPError(http.StatusForbidden, "cannot update others")
    }
    var req UpdateUserReq
    if err := c.Bind(&req); err != nil {
        return badRequest(c, "invalid request")
    }
    updates := map[string]interface{}{}
    if req.Nickname != "" {
        updates["nickname"] = req.Nickname
    }
    if req.Avatar != "" {
        updates["avatar"] = req.Avatar
    }
    if len(updates) == 0 {
        return badRequest(c, "no fields to update")
    }
    if err := models.DB.Model(&models.User{}).Where("id = ?", userID).Updates(updates).Error; err != nil {
        return echo.NewHTTPError(http.StatusInternalServerError, "update error")
    }
    var user models.User
    models.DB.First(&user, userID)
    return c.JSON(http.StatusOK, map[string]interface{}{
        "id":       user.ID,
        "username": user.Username,
        "nickname": user.Nickname,
        "avatar":   user.Avatar,
    })
}