# 快速开始指南

## 1. 初始化项目

```bash
# 下载依赖
go mod download

# 或者使用 Makefile
make deps
```

## 2. 配置数据库

### 方式一：使用 SQLite（推荐用于开发）

创建 `.env` 文件：

```env
APP_NAME=search_backend
APP_PORT=8080
APP_MODE=debug

DB_TYPE=sqlite
DB_PATH=./data/search.db
```

### 方式二：使用 MySQL

创建 `.env` 文件：

```env
APP_NAME=search_backend
APP_PORT=8080
APP_MODE=debug

DB_TYPE=mysql
DB_HOST=localhost
DB_PORT=3306
DB_USER=root
DB_PASSWORD=your_password
DB_NAME=search_db
DB_CHARSET=utf8mb4
```

**注意**: 使用 MySQL 前，请确保已创建数据库：
```sql
CREATE DATABASE search_db CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;
```

## 3. 运行应用

```bash
# 方式一：直接运行
go run main.go

# 方式二：使用 Makefile
make run
```

应用将在 `http://localhost:8080` 启动。

## 4. 测试 API

### 健康检查
```bash
curl http://localhost:8080/health
```

### 创建用户
```bash
curl -X POST http://localhost:8080/api/v1/users \
  -H "Content-Type: application/json" \
  -d '{
    "username": "testuser",
    "email": "test@example.com",
    "password": "password123"
  }'
```

### 获取所有用户
```bash
curl http://localhost:8080/api/v1/users
```

### 获取指定用户
```bash
curl http://localhost:8080/api/v1/users/1
```

### 更新用户
```bash
curl -X PUT http://localhost:8080/api/v1/users/1 \
  -H "Content-Type: application/json" \
  -d '{
    "username": "updateduser",
    "email": "updated@example.com",
    "password": "newpassword"
  }'
```

### 删除用户
```bash
curl -X DELETE http://localhost:8080/api/v1/users/1
```

## 5. 编译生产版本

```bash
# 方式一：直接编译
go build -o search_backend main.go

# 方式二：使用 Makefile
make build
```

## 常见问题

### 问题：数据库连接失败

**SQLite**: 确保 `data` 目录有写入权限
```bash
mkdir -p data
chmod 755 data
```

**MySQL**: 检查 MySQL 服务是否运行，以及数据库配置是否正确

### 问题：端口被占用

修改 `.env` 文件中的 `APP_PORT` 为其他端口，如 `8081`

