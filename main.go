package main

import (
	"log"

	"forum-hot-demo/config"
	"forum-hot-demo/routes"

	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
)

func main() {
	// 初始化配置
	config.Init()

	// 创建 Echo 实例
	e := echo.New()

	// 中间件
	e.Use(middleware.Logger())
	e.Use(middleware.Recover())
	e.Use(middleware.CORS())

	// 设置路由
	routes.Setup(e)

	// 启动服务器
	log.Printf("Server starting on port %s", config.App.Server.Port)
	if err := e.Start(":" + config.App.Server.Port); err != nil {
		log.Fatal(err)
	}
}
