# 项目架构与底层原理

这份文档按后端新手视角解释项目怎么工作，先看整体链路，再看每层负责什么。

## 一句话架构

浏览器或 curl 发送 HTTP 请求到 Echo；Echo 根据路由找到 handler；handler 做参数校验和登录判断；真正的业务状态写入 MySQL；Redis 用来维护热度榜缓存；最终 handler 返回 JSON。

```text
Client
  -> Echo 路由 / 中间件
  -> handlers: 参数、权限、HTTP 响应
  -> services: 热度、批量点赞、搜索等业务逻辑
  -> models + GORM
  -> MySQL 持久化数据
  -> Redis 热榜缓存
```

## 目录职责

| 目录 | 作用 |
|---|---|
| `main.go` | 程序入口：加载配置、连接 MySQL/Redis、注册路由、启动 HTTP 服务 |
| `config/` | 读取环境变量，例如端口、数据库地址、Redis 地址 |
| `routes/` | 集中声明 URL 到 handler 的映射 |
| `middleware/` | 登录态校验。当前使用 Cookie Session 识别当前用户 |
| `handlers/` | HTTP 层：解析 JSON、读路径参数、调用数据库或 service、返回 JSON |
| `services/` | 业务层：热度更新、批量点赞、搜索逻辑 |
| `models/` | GORM 数据模型，对应 MySQL 表 |
| `migrations/` | 手写 SQL 初始化脚本，便于理解表结构 |
| `scripts/` | 启动、停止、自测脚本 |
| `docs/` | 过程说明和架构文档 |

## 登录态原理

项目用 Cookie Session，而不是 JWT。

1. 用户注册时，密码不会明文存库，会用 `bcrypt` 生成 `password_hash`。
2. 用户登录成功后，服务端把 `user_id` 写进名为 `session` 的 Cookie。
3. 后续请求带上 Cookie，`middleware.AuthRequired` 从 Cookie 里取出 `user_id`。
4. handler 通过 `middleware.GetUserID(c)` 得到“当前用户”。

所以验收时需要 `curl -c cookies.txt` 保存 Cookie，后续请求用 `curl -b cookies.txt` 带回 Cookie。

## 数据模型

| 表 | 关键字段 | 说明 |
|---|---|---|
| `users` | `username`, `password_hash`, `nickname`, `avatar` | 用户资料 |
| `topics` | `user_id`, `title`, `content`, `heat_score` | 话题和当前热度 |
| `likes` | `user_id`, `topic_id` | 点赞记录，`user_id + topic_id` 唯一 |
| `comments` | `topic_id`, `parent_id`, `content` | 评论和回复，`parent_id` 为空表示一级评论 |
| `heat_logs` | `topic_id`, `delta`, `reason` | 热度变化流水，方便追溯 |

`likes` 表使用唯一索引保证“同一用户不能重复点赞同一话题”。即使高并发下两个请求同时点赞，数据库唯一索引也会拦住重复数据。

## 热度规则

当前规则很简单，便于验收：

| 行为 | 热度变化 | 记录 reason |
|---|---:|---|
| 发布话题 | `+5` | `publish` |
| 点赞 | `+1` | `like` |
| 取消点赞 | `-1` | `unlike` |
| 批量点赞 | `+1` | `batch_like` |
| 评论 | `+2` | `comment` |
| 回复评论 | `+2` | `reply` |

一次热度变化会同时做两件事：

1. 更新 `topics.heat_score`，这是热搜榜的权威数据。
2. 插入 `heat_logs`，记录这次为什么变动。

这两步放在同一个 MySQL 事务里。事务的意思是：要么都成功，要么都失败，不会出现“点赞成功但热度流水没写”这类半成功状态。

## Redis 与一致性

项目里 Redis 保存一个有序集合 `hot:topics`，成员是话题 ID，分数是热度。

当前热搜接口以 MySQL 的 `topics.heat_score` 为准返回榜单，Redis 作为缓存同步目标：

- 每次热度更新提交后，会调用 `SyncHeatToRedis` 把该话题最新热度写到 Redis。
- 后台 worker 每 5 秒全量同步一次 MySQL 话题热度到 Redis。
- 如果某次 Redis 写入失败，MySQL 仍是权威数据，后台同步会让 Redis 收敛。

这个设计对 Demo 更稳：验收时榜单不会因为缓存延迟而看不到刚刚的点赞效果。

## 批量点赞语义

`POST /api/topics/batch-like` 接收多个 `topic_ids`，返回每个目标的结果。

规则：

- 已点赞：该项失败，返回 `already liked`。
- 话题不存在：该项失败，返回 `topic not found`。
- 合法且未点赞：该项成功，插入点赞记录，热度 `+1`。
- 如果遇到数据库级异常，整批事务回滚，已标记成功的项会返回 `batch rolled back`。

也就是说，普通业务失败是“逐项失败，其他项继续成功”；系统异常才“整批回滚”。

## 并发与一致性说明

高并发点赞最容易出问题的是重复点赞和热度错加。

项目使用三层保护：

1. `likes` 上有唯一索引，保证同一用户对同一话题只能有一条点赞记录。
2. 点赞记录插入和 `heat_score = heat_score + 1` 在同一个事务里完成。
3. `heat_score + ?` 是数据库原子更新，不需要先查出旧值再写回，减少并发覆盖问题。

因此并发请求下，长期权威结果以 MySQL 为准，Redis 排行最多短暂滞后，并会在单话题同步或 5 秒后台同步后收敛。
