# Family Planner 🏠

一个面向家庭的集成管理 Web 应用，涵盖课外班课时管理、运动数据记录、错题归纳、家庭收支规划四大模块。  
采用 **Vue 3 + TypeScript + Tailwind CSS (v4)** 构建前端，**Go (Gin) + GORM** 构建后端，**MariaDB** 作为数据库，所有服务通过 **Docker Compose** 一键部署。

## 技术栈

| 层 | 技术 |
|---|---|
| 前端 | Vue 3, TypeScript, Vite, Pinia, Vue Router, Axios, ECharts, Tailwind CSS v4 |
| 后端 | Go 1.21+, Gin, GORM, Viper, JWT |
| 数据库 | MariaDB 10.11 |
| 容器化 | Docker, Docker Compose (V2) |

## 前提条件

- **Docker** 及 **Docker Compose (V2)** 已安装
- **Make**（可选，但推荐，以便使用提供的 Makefile）

> 确保 `docker compose` 命令可用（不是 `docker-compose`）。如果系统没有，请参考 [官方安装指南](https://docs.docker.com/compose/install/)。

## 快速开始

### 1. 克隆项目
```bash
git clone <your-repo-url>
cd family-planner
```

### 2. 准备环境变量
```bash
cp .env.example .env
```
编辑 `.env` 文件，设置数据库密码和 JWT 密钥：
```dotenv
DB_PASSWORD=your_secure_password
JWT_SECRET=your_super_secret_key
```

### 3. 启动全部服务（推荐）
```bash
make build
# 或者直接使用 docker compose
docker compose up -d --build
```

等待片刻，所有容器将启动。访问 `http://localhost` 即可进入应用。

### 4. 只启动数据库（用于本地开发调试）
```bash
make dev-db
# 然后分别在前端和后端目录下执行 npm run dev 和 go run cmd/server/main.go
```

## 开发模式运行

如果你需要在本地分别调试前后端：

1. 启动数据库（Docker）：
   ```bash
   make dev-db
   ```

2. 后端（在 `backend/` 目录下）：
   ```bash
   go run cmd/server/main.go
   ```
   后端默认监听 `8080` 端口。

3. 前端（在 `frontend/` 目录下）：
   ```bash
   npm install   # 首次运行安装依赖
   npm run dev
   ```
   前端开发服务器默认 `3000` 端口，Vite 已配置代理转发 `/api` 请求到后端。

## 常用命令

| 命令 | 说明 |
|---|---|
| `make build` | 构建并启动所有服务（生产模式） |
| `make dev-db` | 只启动数据库 |
| `make down` | 停止并删除所有容器（保留数据） |
| `make down -v` | 停止并删除所有容器及数据卷（谨慎！） |
| `docker compose logs -f` | 查看实时日志 |
| `docker compose exec backend sh` | 进入后端容器调试 |

## 数据库初始化

首次启动时，`backend/migrations/init.sql` 会自动执行，创建必要的表结构。  
如需手动迁移，可以连接到数据库：
```bash
docker exec -it family-db mysql -ufamily_user -p
```
输入 `.env` 中设置的密码即可。

## 访问应用

- **前端页面**：`http://localhost`
- **后端 API**：`http://localhost:8080/api/v1`
- **健康检查**：`http://localhost:8080/ping`

## 目录结构概览

```
.
├── backend/               # Go 后端（分层架构）
│   ├── cmd/server/        # 入口
│   ├── internal/          # 业务（config/model/repository/service/handler/router）
│   ├── migrations/        # SQL 初始化脚本
│   └── Dockerfile
├── frontend/              # Vue 前端
│   ├── src/               # 源码（api/views/components/stores/utils）
│   ├── public/
│   ├── Dockerfile
│   └── nginx.conf         # 生产环境 Nginx 配置
├── docker-compose.yml     # 服务编排
├── Makefile               # 便捷命令
├── .env.example           # 环境变量模板
└── README.md
```

## 注意事项

- 本应用使用 **Tailwind CSS v4**，配置全部写在 CSS 中（`@import "tailwindcss";`），无需 `tailwind.config.js`。
- 如果修改了后端代码，需要重新构建镜像：`docker compose up -d --build backend`。
- 建议在生产环境中使用外部数据库或备份持久化卷。

## 贡献

欢迎提交 Issue 和 Pull Request。请遵循 Go 和 Vue 社区规范。

## 许可证

MIT License（可自行替换）。