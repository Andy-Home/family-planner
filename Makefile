.PHONY: help dev backend frontend build lint clean

# 默认目标：显示帮助信息
help:
	@echo "=============================="
	@echo "  family-planner 项目指令"
	@echo "=============================="
	@echo "  make dev       - 同时启动前后端开发环境"
	@echo "  make backend   - 仅启动 Go 后端 (go run cmd/server/main.go)"
	@echo "  make frontend  - 仅启动 Vue 前端"
	@echo "  make lint      - 检查前后端代码规范"
	@echo "  make build     - 编译前后端生产包"
	@echo "  make clean     - 清理构建缓存"

# 同时启动前后端
dev:
	@echo "🚀 启动后端与前端..."
	make -j2 backend frontend

backend:
	cd backend && go run cmd/server/main.go

frontend:
	cd frontend && npm run dev

# 检查代码规范
lint:
	@echo "🔍 检查后端规范..."
	cd backend && golangci-lint run
	@echo "🔍 检查前端规范..."
	cd frontend && npm run lint
	cd frontend && npm run format

# 编译生产包
build:
	@echo "📦 编译后端..."
	cd backend && go build -o bin/server cmd/server/main.go
	@echo "📦 编译前端..."
	cd frontend && npm run build

# 清理产物
clean:
	rm -rf backend/bin
	rm -rf frontend/dist