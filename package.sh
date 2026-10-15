#!/bin/bash
set -e

# ===================== 配置 =====================
BACKEND_IMAGE="family-backend"
FRONTEND_IMAGE="family-frontend"
TAG="v3.3.2"                         # 可自定义版本标签
OUTPUT_ZIP="family-planner-deploy.zip"
TEMP_DIR="deploy-package"          # 临时打包目录

# ===================== 构建镜像 =====================
echo "🔨 构建后端镜像..."
docker build -t "${BACKEND_IMAGE}:${TAG}" -f ./backend/Dockerfile ./backend

echo "🔨 构建前端镜像..."
docker build -t "${FRONTEND_IMAGE}:${TAG}" -f ./frontend/Dockerfile ./frontend

# ===================== 导出镜像为 .tar =====================
echo "📦 导出镜像文件..."
mkdir -p "${TEMP_DIR}"
docker save -o "${TEMP_DIR}/family-backend.tar" "${BACKEND_IMAGE}:${TAG}"
docker save -o "${TEMP_DIR}/family-frontend.tar" "${FRONTEND_IMAGE}:${TAG}"

# ===================== 复制其他必要文件 =====================
echo "📋 复制 docker-compose.yml 和 .env.example..."
cp docker-compose.yml "${TEMP_DIR}/"
cp .env.example "${TEMP_DIR}/.env.example"   # 如果没有 .env.example，可以创建或使用 .env 模板

# 可选：添加一个 README 说明文件
cat > "${TEMP_DIR}/README.txt" <<EOF
📌 Family Planner 部署说明

1. 将此目录中的所有文件上传到 NAS 上的目标文件夹（例如 /volume1/docker/family-planner）。

2. 进入该目录，加载镜像：
   docker load -i family-backend.tar
   docker load -i family-frontend.tar

3. 复制 .env.example 为 .env 并修改其中的配置（如数据库密码、JWT 密钥等）：
   cp .env.example .env
   vi .env

4. 启动服务：
   docker compose up -d

5. 访问 http://<NAS_IP>:80 使用应用。

注意：
- 如果 NAS 架构与构建架构不同（如 ARM），请在构建时指定平台，例如：
  docker build --platform linux/arm64 ...
- 数据会持久化在 ./data/mariadb 目录，请确保有足够的存储空间。
EOF

# ===================== 打包为 ZIP =====================
echo "📦 打包为 ${OUTPUT_ZIP} ..."
zip -r "${OUTPUT_ZIP}" "${TEMP_DIR}" > /dev/null

# ===================== 清理临时目录 =====================
rm -rf "${TEMP_DIR}"
echo "✅ 打包完成！文件：${OUTPUT_ZIP}"
echo "   （镜像架构：$(docker info --format '{{.Architecture}}')）"
echo "请将此 ZIP 上传到 NAS，解压并按 README.txt 操作。"