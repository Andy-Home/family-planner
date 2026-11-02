FROM node:22-alpine AS builder
WORKDIR /app

# 装 pnpm（版本与本地一致）
RUN npm install -g pnpm@9

# 先只拷依赖清单，利用 Docker layer cache
COPY package.json pnpm-lock.yaml ./
RUN pnpm install --frozen-lockfile

# 再拷源码并构建
COPY . .
RUN pnpm build

FROM nginx:alpine
COPY --from=builder /app/dist /usr/share/nginx/html
COPY nginx.conf /etc/nginx/conf.d/default.conf
EXPOSE 80