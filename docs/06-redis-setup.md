# Step 6: Redis 配置

## 状态
Redis 已安装并运行。

## 环境
- Redis 版本: 8.6.2
- 服务状态: 已启动
- 连接测试: PONG（正常）

## 默认配置
- Host: localhost
- Port: 6379
- 无密码

## 连接测试
```bash
redis-cli ping
# 应返回: PONG
```

## 应用配置
在 `config/config.go` 中已配置：
```go
Redis: RedisConfig{
    Host: getEnv("REDIS_HOST", "localhost"),
    Port: getEnv("REDIS_PORT", "6379"),
}
```

## 如需密码保护
编辑 `/opt/homebrew/etc/redis.conf`（Homebrew 安装）：
```
requirepass your_redis_password
```
然后重启服务：
```bash
brew services restart redis
```
