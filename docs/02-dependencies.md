# Step 2: 安装 Go 依赖

## 目的
安装项目所需的所有第三方库。

## 依赖列表
| 包 | 版本 | 用途 |
|---|---|---|
| github.com/labstack/echo/v4 | v4.13.0 | Web 框架 |
| github.com/labstack/echo-contrib | v0.17.0 | Echo 生态组件 |
| gorm.io/gorm | v1.26.1 | ORM 框架 |
| gorm.io/driver/mysql | v1.5.7 | MySQL 驱动 |
| github.com/redis/go-redis/v9 | v9.7.0 | Redis 客户端 |
| github.com/gorilla/sessions | v1.2.2 | Session 管理 |
| golang.org/x/crypto | v0.28.0 | 加密工具 |

## 操作
```bash
go get github.com/labstack/echo/v4@v4.13.0 ...
```

## 代理问题
如果默认 Go proxy 超时，使用国内镜像：
```bash
GOPROXY=https://goproxy.cn,direct go get ...
```

## 结果
依赖写入 `go.mod`，校验和写入 `go.sum`（自动维护依赖版本一致性）。
