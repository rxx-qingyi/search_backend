.PHONY: run build clean deps test help

# 默认目标
help:
	@echo "可用的命令:"
	@echo "  make deps    - 下载依赖"
	@echo "  make run     - 运行应用"
	@echo "  make build   - 编译应用"
	@echo "  make clean   - 清理编译文件"
	@echo "  make test    - 运行测试"

# 下载依赖
deps:
	@echo "下载 Go 依赖..."
	@go mod download
	@go mod tidy

# 运行应用
run:
	@echo "启动应用..."
	@go run main.go

# 编译应用
build:
	@echo "编译应用..."
	@go build -o search_backend main.go
	@echo "编译完成: ./search_backend"

# 清理编译文件
clean:
	@echo "清理编译文件..."
	@rm -f search_backend
	@rm -rf data/*.db
	@echo "清理完成"

# 运行测试
test:
	@echo "运行测试..."
	@go test ./...

