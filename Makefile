# 本地开发：只启动数据库，前后端在 VSCode 终端分别跑
dev-db:
	docker compose up -d mariadb

# 本地开发：全量构建并启动（模拟生产环境）
build:
	docker compose up -d --build

# 查看日志
logs:
	docker compose logs -f

# 停止并清理
down:
	docker compose down -v

#重启
restart:
	docker compose down
	docker compose up -d

# 热更新开发（需要开两个终端）
.PHONY: dev-backend
dev-backend:
	cd backend && go run cmd/server/main.go

.PHONY: dev-frontend
dev-frontend:
	cd frontend && npm run dev