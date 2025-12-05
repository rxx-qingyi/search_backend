# Search Backend

基于 Gin + GORM + MySQL/SQLite 的单体应用后端项目。

## 技术栈

- **Web 框架**: Gin
- **ORM**: GORM
- **数据库**: MySQL / SQLite
- **配置管理**: godotenv
- **认证**: JWT (JSON Web Token)
- **密码加密**: bcrypt

## 项目结构

```
search_backend/
├── config/          # 配置管理
│   └── config.go
├── database/        # 数据库连接和迁移
│   └── database.go
├── models/          # 数据模型
│   └── user.go
├── controllers/     # 控制器
│   └── user_controller.go
├── routes/          # 路由配置
│   └── routes.go
├── middleware/      # 中间件
│   ├── cors.go
│   ├── logger.go
│   └── auth.go      # JWT 认证中间件
├── utils/           # 工具类
│   └── jwt.go       # JWT 工具
├── main.go          # 应用入口
├── go.mod           # Go 模块文件
├── .env.example     # 环境变量示例
└── README.md        # 项目说明
```

## 快速开始

### 1. 安装依赖

```bash
go mod download
```

### 2. 配置环境变量

复制 `.env.example` 为 `.env` 并修改配置：

```bash
cp .env.example .env
```

**使用 MySQL:**
```env
DB_TYPE=mysql
DB_HOST=localhost
DB_PORT=3306
DB_USER=root
DB_PASSWORD=your_password
DB_NAME=search_db
```

**使用 SQLite:**
```env
DB_TYPE=sqlite
DB_PATH=./data/search.db
```

**JWT 配置:**
```env
JWT_SECRET=your-secret-key-change-in-production
```

### 3. 运行应用

```bash
go run main.go
```

服务器将在 `http://localhost:8080` 启动。

## API 接口

### 健康检查

```
GET /health
```

### 认证接口

- `POST /auth/login` - 用户登录（无需 token）

**登录请求示例:**
```bash
curl -X POST http://localhost:8080/auth/login \
  -H "Content-Type: application/json" \
  -d '{
    "username": "testuser",
    "password": "password123"
  }'
```

**登录响应示例:**
```json
{
  "token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...",
  "user": {
    "id": 1,
    "username": "testuser",
    "email": "test@example.com"
  },
  "message": "登录成功"
}
```

### 用户管理（需要 token）

所有用户管理接口都需要在请求头中携带 JWT token：

```
Authorization: Bearer <token>
```

- `GET /api/v1/users` - 获取所有用户
- `GET /api/v1/users/:id` - 获取指定用户
- `POST /api/v1/users` - 创建用户
- `PUT /api/v1/users/:id` - 更新用户
- `DELETE /api/v1/users/:id` - 删除用户

### 收藏网站管理（需要 token）

所有收藏网站接口都需要在请求头中携带 JWT token：

```
Authorization: Bearer <token>
```

- `GET /api/v1/bookmarks` - 获取所有收藏
- `GET /api/v1/bookmarks/search?keyword=xxx` - 搜索收藏
- `GET /api/v1/bookmarks/:id` - 获取指定收藏
- `POST /api/v1/bookmarks` - 创建收藏
- `POST /api/v1/bookmarks/add` - 新增收藏
- `PUT /api/v1/bookmarks/:id` - 更新收藏
- `DELETE /api/v1/bookmarks/:id` - 删除收藏

### 使用示例

**1. 创建用户（需要先创建用户才能登录）:**
```bash
curl -X POST http://localhost:8080/api/v1/users \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer <token>" \
  -d '{
    "username": "testuser",
    "email": "test@example.com",
    "password": "password123"
  }'
```

**2. 登录获取 token:**
```bash
curl -X POST http://localhost:8080/auth/login \
  -H "Content-Type: application/json" \
  -d '{
    "username": "testuser",
    "password": "password123"
  }'
```

**3. 使用 token 访问受保护的接口:**
```bash
# 获取所有用户
curl http://localhost:8080/api/v1/users \
  -H "Authorization: Bearer <your-token>"

# 创建收藏网站
curl -X POST http://localhost:8080/api/v1/bookmarks/add \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer <your-token>" \
  -d '{
    "name": "GitHub",
    "url": "https://github.com",
    "description": "代码托管平台"
  }'

# 搜索收藏网站
curl "http://localhost:8080/api/v1/bookmarks/search?keyword=github" \
  -H "Authorization: Bearer <your-token>"
```

## 开发说明

### 添加新模型

1. 在 `models/` 目录下创建新的模型文件
2. 在 `main.go` 的 `AutoMigrate` 中添加新模型
3. 创建对应的控制器和路由

### 添加新路由

在 `routes/routes.go` 中添加新的路由组和处理器。

## 环境变量说明

| 变量名 | 说明 | 默认值 |
|--------|------|--------|
| APP_NAME | 应用名称 | search_backend |
| APP_PORT | 服务端口 | 8080 |
| APP_MODE | 运行模式 (debug/release) | debug |
| DB_TYPE | 数据库类型 (mysql/sqlite) | sqlite |
| DB_HOST | MySQL 主机地址 | localhost |
| DB_PORT | MySQL 端口 | 3306 |
| DB_USER | MySQL 用户名 | root |
| DB_PASSWORD | MySQL 密码 | - |
| DB_NAME | MySQL 数据库名 | search_db |
| DB_CHARSET | MySQL 字符集 | utf8mb4 |
| DB_PATH | SQLite 数据库路径 | ./data/search.db |
| JWT_SECRET | JWT 密钥（生产环境请修改） | your-secret-key-change-in-production |

## 许可证

MIT

