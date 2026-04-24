package main

import (
    "context"
    "log"
    "time"

    "github.com/labstack/echo/v4"
    echomiddleware "github.com/labstack/echo/v4/middleware"
    "github.com/redis/go-redis/v9"

    "forum-hot-demo/config"
    "forum-hot-demo/middleware"
    "forum-hot-demo/models"
    "forum-hot-demo/routes"
    "forum-hot-demo/services"
)

func main() {
    // 初始化配置
    config.Init()

    // 初始化数据库
    if err := models.InitDB(config.App); err != nil {
        log.Fatalf("DB init failed: %v", err)
    }
    if err := models.AutoMigrate(); err != nil {
        log.Fatalf("AutoMigrate failed: %v", err)
    }

    // 初始化 Redis
    rdb := redis.NewClient(&redis.Options{
        Addr: config.App.Redis.Host + ":" + config.App.Redis.Port,
    })
    ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
    defer cancel()
    if err := rdb.Ping(ctx).Err(); err != nil {
        log.Fatalf("Redis ping failed: %v", err)
    }
    log.Println("Redis connected")

    // 初始化 Session
    middleware.InitSession(config.App.Session.Secret)

    // 初始化 Services
    heatSvc := services.NewHeatService(rdb)
    batchSvc := services.NewBatchService(heatSvc)

    // 启动热度同步 worker
    stopCh := make(chan struct{})
    heatSvc.StartHeatSyncWorker(stopCh)

    // 创建 Echo 实例
    e := echo.New()
    e.HideBanner = true

    // 中间件
    e.Use(echomiddleware.Logger())
    e.Use(echomiddleware.Recover())
    e.Use(echomiddleware.CORS())

    // 设置路由
    routes.Setup(e, heatSvc, batchSvc)

    // 启动服务器
    log.Printf("Server starting on port %s", config.App.Server.Port)
    if err := e.Start(":" + config.App.Server.Port); err != nil {
        log.Fatal(err)
    }
}
