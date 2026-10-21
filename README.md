# 家庭小管家 (Family Planner)

一个面向家庭的集成管理 Web 应用，涵盖课外班课时管理、运动打卡记录、错题归纳、家庭收支规划以及带奖励机制的待办事项。采用前后端分离架构，支持 Docker 一键部署（适合部署在 NAS 上）。

## 🛠️ 技术栈

- **前端**: Vue 3 + TypeScript + Vite + Tailwind CSS (v4) + Pinia + ECharts
- **后端**: Go (Gin 框架) + GORM
- **数据库**: MariaDB 11.4
- **部署**: Docker & Docker Compose (支持单机/NAS部署)

## 📦 核心功能模块

- **👥 用户与权限**：多家庭成员共享，基于 JWT 鉴权，区分 Admin（家长）与 Child（孩子）角色。数据按家庭 (FamilyID) 严格隔离。
- **📚 课时管理**：支持「按次扣减（课时卡）」与「按有效期打卡（周期卡）」两种模式。支持批量给孩子分配课程。
- **🏋️ 运动管理**：内置《囚徒健身》六艺十式等级体系，自动计算训练积分，支持按历史最高等级动态生成热身组，包含趋势图与历史记录。
- **📝 待办事项**：支持通用子任务系统。父母可分配任务给孩子，完成子任务自动完成主任务；支持与课时联动（完成课程待办自动打卡或扣课时）；支持周期性重复任务。
- **🏆 奖励系统**：孩子通过完成任务获取积分与碎片，可用碎片兑换奖励券（如奶茶券），支持 3D 图标配置，家长在审批中心核销。

## 🚀 快速启动 (本地开发)

1. **克隆项目并配置环境变量**
   ```bash
   cp .env.example .env
   # 编辑 .env 文件，修改数据库密码、JWT 密钥等
   ```

2. **启动数据库 (Docker)**
   ```bash
   make dev-db
   # 或直接运行: docker compose up -d mariadb
   ```

3. **启动后端 (Go)**
   ```bash
   cd backend
   go mod tidy
   go run cmd/server/main.go
   # 后端运行在 http://localhost:8080
   ```

4. **启动前端 (Vue)**
   ```bash
   cd frontend
   npm install
   npm run dev
   # 前端运行在 http://localhost:3000 (已配置 API 代理)
   ```

## 🐳 生产环境部署 (Docker Compose)

确保服务器/NAS上已安装 Docker 和 Docker Compose。

```bash
# 1. 构建并启动所有服务
make build
# 或直接运行: docker compose up -d --build

# 2. 查看运行日志
docker compose logs -f

# 3. 停止服务
make down
```

**数据持久化说明**：
- 数据库数据保存在本地 `./data/mariadb` 目录。
- 上传的图片/附件保存在本地 `./data/uploads` 目录。
更新容器或重启宿主机**不会**导致数据丢失。

## 🔐 环境变量说明

在根目录 `.env` 中配置：
- `DB_ROOT_PASSWORD`: 数据库 root 密码
- `DB_PASSWORD`: 业务数据库密码
- `DB_NAME`: 数据库名 (默认 `family_planner`)
- `DB_USER`: 数据库用户
- `JWT_SECRET`: JWT 签名密钥 (务必修改)
- `UPLOAD_DIR`: 附件与图片上传目录 (容器内路径)