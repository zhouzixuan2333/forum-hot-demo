package routes

import (
	"github.com/labstack/echo/v4"
	echomiddleware "github.com/labstack/echo/v4/middleware"

	"forum-hot-demo/handlers"
	"forum-hot-demo/middleware"
	"forum-hot-demo/services"
)

func Setup(e *echo.Echo, heatSvc *services.HeatService, batchSvc *services.BatchService) {
	e.Use(echomiddleware.Logger())
	e.Use(echomiddleware.Recover())
	e.Use(echomiddleware.CORS())

	authH := handlers.NewAuthHandler()
	userH := handlers.NewUserHandler()
	topicH := handlers.NewTopicHandler(heatSvc)
	hotH := handlers.NewHotHandler(heatSvc)
	likeH := handlers.NewLikeHandler(heatSvc)
	commentH := handlers.NewCommentHandler(heatSvc)
	batchH := handlers.NewBatchHandler(batchSvc)

	api := e.Group("/api")

	// Auth
	api.POST("/register", authH.Register)
	api.POST("/login", authH.Login)
	api.POST("/logout", authH.Logout)

	// Users
	api.GET("/users/:id", userH.GetUser)
	api.PUT("/users/:id", userH.UpdateUser, middleware.AuthRequired)

	// Topics
	api.GET("/topics", topicH.ListTopics)
	api.GET("/topics/:id", topicH.GetTopic)
	api.GET("/topics/search", topicH.SearchTopics)
	api.POST("/topics", topicH.CreateTopic, middleware.AuthRequired)

	// Hot
	api.GET("/hot", hotH.GetHotList)

	// Likes
	api.POST("/topics/:id/like", likeH.LikeTopic, middleware.AuthRequired)
	api.DELETE("/topics/:id/like", likeH.UnlikeTopic, middleware.AuthRequired)
	api.GET("/users/:id/likes", likeH.GetUserLikes)
	api.GET("/topics/:id/likes/count", likeH.GetTopicLikeCount)

	// Batch
	api.POST("/topics/batch-like", batchH.BatchLike, middleware.AuthRequired)

	// Comments
	api.GET("/topics/:id/comments", commentH.ListComments)
	api.POST("/topics/:id/comments", commentH.CreateComment, middleware.AuthRequired)
	api.POST("/topics/:id/comments/:comment_id/reply", commentH.ReplyComment, middleware.AuthRequired)
}
