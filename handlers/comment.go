package handlers

import (
    "net/http"

    "github.com/labstack/echo/v4"

    "forum-hot-demo/models"
    "forum-hot-demo/middleware"
    "forum-hot-demo/services"
)

type CommentHandler struct {
    heatSvc *services.HeatService
}

func NewCommentHandler(heatSvc *services.HeatService) *CommentHandler {
    return &CommentHandler{heatSvc: heatSvc}
}

type CreateCommentReq struct {
    Content string `json:"content"`
}

func (h *CommentHandler) CreateComment(c echo.Context) error {
    userID := middleware.GetUserID(c)
    topicID := parseID(c.Param("id"))
    if topicID == 0 {
        return badRequest(c, "invalid topic id")
    }
    var topic models.Topic
    if err := models.DB.First(&topic, topicID).Error; err != nil {
        return echo.NewHTTPError(http.StatusNotFound, "topic not found")
    }
    var req CreateCommentReq
    if err := c.Bind(&req); err != nil || req.Content == "" {
        return badRequest(c, "content required")
    }
    comment := &models.Comment{
        UserID:  userID,
        TopicID: topicID,
        Content: req.Content,
    }
    if err := models.DB.Create(comment).Error; err != nil {
        return echo.NewHTTPError(http.StatusInternalServerError, "create comment error")
    }
    h.heatSvc.AddHeatAsync(topicID, 2, "comment")
    var user models.User
    models.DB.First(&user, userID)
    comment.User = user
    return c.JSON(http.StatusCreated, comment)
}

func (h *CommentHandler) ListComments(c echo.Context) error {
    topicID := parseID(c.Param("id"))
    var comments []models.Comment
    models.DB.Preload("User").Where("topic_id = ? AND parent_id IS NULL", topicID).Order("created_at ASC").Find(&comments)
    for i := range comments {
        var replies []models.Comment
        models.DB.Preload("User").Where("parent_id = ?", comments[i].ID).Order("created_at ASC").Find(&replies)
        comments[i].Replies = replies
    }
    return c.JSON(http.StatusOK, map[string]interface{}{
        "comments": comments,
        "count":    len(comments),
    })
}

type ReplyCommentReq struct {
    Content string `json:"content"`
}

func (h *CommentHandler) ReplyComment(c echo.Context) error {
    userID := middleware.GetUserID(c)
    topicID := parseID(c.Param("id"))
    commentID := parseID(c.Param("comment_id"))
    var parent models.Comment
    if err := models.DB.First(&parent, commentID).Error; err != nil {
        return echo.NewHTTPError(http.StatusNotFound, "comment not found")
    }
    if parent.TopicID != topicID {
        return badRequest(c, "comment does not belong to this topic")
    }
    var req ReplyCommentReq
    if err := c.Bind(&req); err != nil || req.Content == "" {
        return badRequest(c, "content required")
    }
    reply := &models.Comment{
        UserID:   userID,
        TopicID:  topicID,
        ParentID: &commentID,
        Content:  req.Content,
    }
    if err := models.DB.Create(reply).Error; err != nil {
        return echo.NewHTTPError(http.StatusInternalServerError, "reply error")
    }
    h.heatSvc.AddHeatAsync(topicID, 2, "reply")
    var user models.User
    models.DB.First(&user, userID)
    reply.User = user
    return c.JSON(http.StatusCreated, reply)
}
