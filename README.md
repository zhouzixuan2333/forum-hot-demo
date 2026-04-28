# 论坛热搜 Demo

这是一个 Go + Echo + GORM + MySQL + Redis + Cookie Session 实现的论坛热搜后端 Demo。核心流程是：注册登录后，用户可以发布话题、点赞、评论、搜索，并按热度查看热搜榜。

## 一键启动

服务器已按下面的默认环境变量配置：

```bash
cd /root/apps/forum-hot-demo
bash scripts/start-server.sh
```

停止服务：

```bash
cd /root/apps/forum-hot-demo
bash scripts/stop-server.sh
```

本项目默认监听 `8080`，本机验证地址是 `http://127.0.0.1:8080`。如果要换端口：

```bash
SERVER_PORT=8081 bash scripts/start-server.sh
```

## 自测步骤

可以直接运行脚本：

```bash
cd /root/apps/forum-hot-demo
bash scripts/self-test.sh
```

也可以手动执行核心流程：

```bash
curl -X POST http://127.0.0.1:8080/api/register \
  -H "Content-Type: application/json" \
  -d '{"username":"user1","password":"123456","nickname":"用户1"}'

curl -X POST http://127.0.0.1:8080/api/login \
  -H "Content-Type: application/json" \
  -c cookies.txt \
  -d '{"username":"user1","password":"123456"}'

curl -X POST http://127.0.0.1:8080/api/topics \
  -H "Content-Type: application/json" \
  -b cookies.txt \
  -d '{"title":"Go 真好玩","content":"学习 Go 中"}'

curl http://127.0.0.1:8080/api/hot?limit=10

curl -X POST http://127.0.0.1:8080/api/topics/1/like \
  -b cookies.txt
```

## 主要接口

| 功能 | 方法和路径 | 说明 |
|---|---|---|
| 注册 | `POST /api/register` | 创建用户，密码用 bcrypt 存哈希 |
| 登录 | `POST /api/login` | 写入 Cookie Session |
| 查看用户 | `GET /api/users/:id` | 查看用户基本资料 |
| 修改用户 | `PUT /api/users/:id` | 只能改自己，支持昵称和头像 |
| 发布话题 | `POST /api/topics` | 登录后发布，初始热度 +5 |
| 话题列表 | `GET /api/topics?page=1&size=10` | 按创建时间分页 |
| 话题详情 | `GET /api/topics/:id` | 查看单个话题 |
| 热搜榜 | `GET /api/hot?limit=10` | 按 `heat_score` 倒序 |
| 点赞 | `POST /api/topics/:id/like` | 同一用户不能重复点赞，热度 +1 |
| 取消点赞 | `DELETE /api/topics/:id/like` | 热度 -1 |
| 用户点赞列表 | `GET /api/users/:id/likes` | 查询用户点过的话题 |
| 点赞数 | `GET /api/topics/:id/likes/count` | 查询话题点赞总数 |
| 批量点赞 | `POST /api/topics/batch-like` | 对多个话题点赞，逐项返回结果 |
| 搜索 | `GET /api/topics/search?q=Go` | 搜索标题或内容 |
| 评论 | `POST /api/topics/:id/comments` | 评论热度 +2 |
| 回复评论 | `POST /api/topics/:id/comments/:comment_id/reply` | 父子评论，回复热度 +2 |

## 文档

- [项目架构与底层原理](docs/07-architecture-and-principles.md)
- [服务器部署与运行记录](docs/08-server-runbook.md)
- [Go Module 初始化](docs/01-go-module-init.md)
- [依赖说明](docs/02-dependencies.md)
- [项目结构](docs/03-project-structure.md)
- [编译验证](docs/04-build-verification.md)
- [MySQL 配置](docs/05-mysql-setup.md)
- [Redis 配置](docs/06-redis-setup.md)
