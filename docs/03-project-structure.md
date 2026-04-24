# Step 3: 项目目录结构

## 目的
建立清晰的项目组织结构。

## 目录结构
```
forum-hot-demo/
├── main.go              # 程序入口
├── go.mod               # 模块定义
├── go.sum               # 依赖校验和
├── config/              # 配置相关
│   └── config.go
├── models/              # 数据模型
├── handlers/            # HTTP 处理器
├── services/            # 业务逻辑
├── middleware/          # 中间件
├── routes/              # 路由定义
├── migrations/          # 数据库迁移
└── docs/                # 文档
```

## 各目录用途
- **config/**: 应用配置（数据库、Redis、App设置）
- **models/**: 数据结构体定义
- **handlers/**: HTTP 请求处理函数
- **services/**: 核心业务逻辑
- **middleware/**: HTTP 中间件（认证、日志等）
- **routes/**: 路由表定义
- **migrations/**: 数据库初始化脚本
