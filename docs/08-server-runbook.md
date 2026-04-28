# 服务器部署与运行记录

目标服务器可以通过下面命令连接：

```bash
ssh ruankai
```

## 已确认环境

服务器当前状态：

| 项 | 状态 |
|---|---|
| 系统用户 | `root` |
| 项目源码目录 | `/root/apps/forum-hot-demo` |
| 旧二进制目录 | `/root/forum-hot-demo` |
| Go | `/usr/local/go/bin/go` |
| MySQL | 已安装并运行，端口 `3306` |
| Redis | 已安装并运行，端口 `6379` |
| 应用端口 | `8080` |

Go 没有进入默认 PATH，所以脚本里会先设置：

```bash
export PATH=/usr/local/go/bin:$PATH
```

## 数据库配置

应用默认使用：

```bash
DB_HOST=127.0.0.1
DB_PORT=3306
DB_USER=forum
DB_PASSWORD=forum_demo_password
DB_NAME=forum_demo
```

初始化数据库时，需要用 MySQL 管理员账号执行：

```sql
CREATE DATABASE IF NOT EXISTS forum_demo DEFAULT CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;
CREATE USER IF NOT EXISTS 'forum'@'127.0.0.1' IDENTIFIED BY 'forum_demo_password';
CREATE USER IF NOT EXISTS 'forum'@'localhost' IDENTIFIED BY 'forum_demo_password';
GRANT ALL PRIVILEGES ON forum_demo.* TO 'forum'@'127.0.0.1';
GRANT ALL PRIVILEGES ON forum_demo.* TO 'forum'@'localhost';
FLUSH PRIVILEGES;
```

项目启动时会执行 GORM `AutoMigrate`，自动创建或补齐表结构；`migrations/init.sql` 是给人读的表结构参考。

## 启动

```bash
cd /root/apps/forum-hot-demo
bash scripts/start-server.sh
```

脚本做的事情：

1. 设置 Go、MySQL、Redis、Session 的默认环境变量。
2. 检查 Redis 是否能 `PING` 通。
3. 执行 `go mod tidy`。
4. 执行 `go build -buildvcs=false -o bin/forum-hot-demo .`。
5. 后台启动服务，把 PID 写入 `tmp/server.pid`，日志写入 `logs/server.log`。

查看日志：

```bash
tail -f /root/apps/forum-hot-demo/logs/server.log
```

停止：

```bash
cd /root/apps/forum-hot-demo
bash scripts/stop-server.sh
```

## 代理说明

如果服务器下载 Go 依赖失败，可以临时使用本地代理。前提是本地 SSH 到服务器时开放反向或正向代理端口，并让服务器能访问本地 `7892`。

常见方式是在本机开一个到服务器的 SSH 连接，转发本地代理端口：

```bash
ssh -R 7892:127.0.0.1:7892 ruankai
```

然后在服务器里：

```bash
export HTTP_PROXY=http://127.0.0.1:7892
export HTTPS_PROXY=http://127.0.0.1:7892
export GOPROXY=https://proxy.golang.org,direct
```

本次服务器已有 Go 和依赖缓存，正常情况下不需要代理。

## 验收自测

```bash
cd /root/apps/forum-hot-demo
bash scripts/self-test.sh
```

脚本会依次执行：

1. 注册用户。
2. 登录并保存 Cookie。
3. 发布话题。
4. 查看热搜榜。
5. 点赞。
6. 重复点赞，确认返回明确失败。
7. 查询点赞数。
8. 搜索话题。

## 本次修复记录

本次为了让需求真正可验收，做了这些改动：

- 修复热度更新：点赞、取消点赞、发布、评论、回复都会更新 `topics.heat_score`，并写 `heat_logs`。
- 热度更新与业务写入放进 MySQL 事务，减少半成功状态。
- 修复 `/api/topics/search` 路由顺序，避免被 `/api/topics/:id` 抢先匹配。
- 批量点赞增加清晰语义：重复和不存在按项失败，系统异常整批回滚。
- 增加 `scripts/start-server.sh`、`scripts/stop-server.sh`、`scripts/self-test.sh`。
- 更新 README 和架构文档，方便后续按步骤复现。

## 本次服务器验证结果

验证时间：2026-04-26。

已执行：

```bash
cd /root/apps/forum-hot-demo
/usr/local/go/bin/go test ./...
/usr/local/go/bin/go build -buildvcs=false -o bin/forum-hot-demo .
bash scripts/start-server.sh
bash scripts/self-test.sh
```

结果：

- `go test ./...` 通过，当前项目没有单元测试文件，所以输出为各包 `[no test files]`。
- 服务已在 `0.0.0.0:8080` 监听，进程名 `forum-hot-demo`。
- 自测链路通过：注册、登录、发布话题、查看热榜、点赞、重复点赞、点赞数、搜索。
- 点赞后自测话题 `heat_score` 从 `5` 变为 `6`，说明热度更新生效。
- 重复点赞返回 `409`，JSON 信息为 `already liked this topic`。

备注：服务器内访问 `127.0.0.1:8080` 正常；本机直接访问公网 `8.160.178.129:8080` 失败。服务器 `ufw` 未开启、`iptables INPUT` 默认 `ACCEPT`，所以更可能是云厂商安全组没有放行 `8080` 入站。如果需要公网验收，需要在云控制台开放 TCP `8080`。
