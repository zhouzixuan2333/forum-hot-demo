# Step 5: MySQL 数据库配置

## 状态
MySQL 服务已安装并运行，但需要配置认证。

## 当前环境
- MySQL 版本: 9.6.0
- 服务状态: 已启动 (brew services)
- 连接测试: 需要配置 root 用户认证

## 问题
MySQL 9.x 默认使用 `auth_socket` 插件，导致普通连接被拒绝。

## 解决方案（需要选择一个）

### 方案 A: 修改 root 用户为密码认证（推荐）
```bash
sudo mysql -u root
```
然后执行：
```sql
ALTER USER 'root'@'localhost' IDENTIFIED WITH mysql_native_password BY 'your_password';
FLUSH PRIVILEGES;
EXIT;
```

### 方案 B: 创建新用户
```bash
sudo mysql -u root
```
```sql
CREATE USER 'forum'@'localhost' IDENTIFIED BY 'forum_password';
GRANT ALL PRIVILEGES ON forum_hot.* TO 'forum'@'localhost';
FLUSH PRIVILEGES;
EXIT;
```

### 方案 C: 使用环境变量
在 `.env` 文件或 shell 配置中设置：
```bash
export DB_HOST=localhost
export DB_PORT=3306
export DB_USER=root
export DB_PASSWORD=your_password
export DB_NAME=forum_hot
```

## 下一步
配置完成后，运行数据库迁移创建表结构。
