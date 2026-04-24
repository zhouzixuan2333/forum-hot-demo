# 论坛热搜 Demo

Go + Echo + GORM + MySQL + Redis + Session 实现的全功能论坛热搜 Demo。

## 自测步骤

### 1. 注册
```bash
curl -X POST http://localhost:8080/api/register \
  -H "Content-Type: application/json" \
  -d '{"username":"user1","password":"123456","nickname":"用户1"}'
```

### 2. 登录
```bash
curl -X POST http://localhost:8080/api/login \
  -H "Content-Type: application/json" \
  -c cookies.txt \
  -d '{"username":"user1","password":"123456"}'
```

### 3. 发布话题
```bash
curl -X POST http://localhost:8080/api/topics \
  -H "Content-Type: application/json" \
  -b cookies.txt \
  -d '{"title":"Go真好玩","content":"学习go中"}'
```

### 4. 看热搜榜
```bash
curl http://localhost:8080/api/hot?limit=10
```

### 5. 点赞
```bash
curl -X POST http://localhost:8080/api/topics/1/like \
  -b cookies.txt
```

### 6. 批量点赞
```bash
curl -X POST http://localhost:8080/api/topics/batch-like \
  -H "Content-Type: application/json" \
  -b cookies.txt \
  -d '{"topic_ids":[1,2,3]}'
```

### 7. 搜索
```bash
curl "http://localhost:8080/api/topics/search?q=Go"
```

### 8. 评论
```bash
curl -X POST http://localhost:8080/api/topics/1/comments \
  -H "Content-Type: application/json" \
  -b cookies.txt \
  -d '{"content":"说的太对了"}'
```