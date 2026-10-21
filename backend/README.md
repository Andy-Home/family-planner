# Family Planner - 后端 (Backend)

基于 Go + Gin + GORM 构建的 RESTful API 服务。

## 🚀 运行命令

```bash
# 整理依赖
go mod tidy

# 运行服务 (默认端口 :8080)
go run cmd/server/main.go

# 编译为二进制文件
go build -o bin/server cmd/server/main.go
```

## 📂 目录结构 (分层架构)

```
internal/
├── config/       # 配置加载 (读取环境变量)
├── handler/      # Gin 路由控制器 (参数绑定、校验、返回)
├── service/      # 核心业务逻辑 (事务处理、算法运算)
├── repository/   # 数据持久层 (纯数据库 CRUD 操作)
├── model/        # GORM 数据结构模型
├── middleware/   # 中间件 (JWT鉴权、权限校验、CORS)
└── util/         # 工具包 (JWT生成、时间处理、运动积分算法)
```

## 🔧 核心机制说明

1. **请求与响应**
   - 所有的 JSON 字段在前后端交互中默认使用 **大驼峰 (PascalCase)**。
   - 统一响应格式: `{"code": 0, "data": ..., "message": ""}`。
   
2. **数据更新 (反射机制)**
   - 更新操作基于 `util.StructToUpdateMap` 将 DTO 中非 nil 的字段转为 Map，再通过 GORM 的 `Updates(map)` 执行，避免零值被忽略。
   
3. **时间处理**
   - 统一使用 `internal/util/datetime.go` 中的时间工具。
   - 默认时区为 `Asia/Shanghai`，时间处理尽量避免直接使用 `time.Now()` 或 `time.Parse`，以防时区漂移。

4. **自动迁移 (AutoMigrate)**
   - 启动时会自动创建/更新数据表结构。如果修改了 `model` 中的字段，重启后数据库列会自动同步。

## 🗄️ 导入工具

项目内包含了历史数据导入工具：
- `cmd/import-courses`: 导入课程及交易记录 (Excel/JSON)。
- `cmd/import-workouts`: 导入锻炼记录及关联的动作组。