# Family Planner - 前端 (Frontend)

基于 Vue 3 + Vite + TypeScript + Tailwind CSS 构建的 SPA 单页应用。

## 🚀 开发命令

```bash
# 安装依赖
npm install

# 启动开发服务器 (默认 http://localhost:3000)
npm run dev

# 构建生产环境静态文件 (输出到 dist/)
npm run build

# 预览构建产物
npm run preview
```

## 📂 目录结构

```
src/
├── api/          # 封装的 Axios 请求接口
├── assets/       # 静态资源 (图片、全局CSS)
├── components/   # 全局通用组件 (日期选择器、图标、弹窗等)
├── composables/  # 组合式函数 (如 Toast 通知)
├── router/       # Vue Router 路由与权限守卫
├── stores/       # Pinia 全局状态管理 (auth, todo, reward 等)
├── types/        # TypeScript 接口定义 (与后端 DTO 保持一致)
├── utils/        # 工具函数 (时间格式化、运动算法、排序等)
└── views/        # 页面级组件
    ├── auth/     # 登录注册页
    ├── course/   # 课时管理模块页
    ├── workout/  # 运动管理模块页
    ├── todo/     # 待办事项模块页
    ├── approval/ # 审批中心页
    └── reward/   # 奖励池页
```

## 🔧 关键配置

- **API 代理**: `vite.config.ts` 中配置了 `/api` 转发至 `http://localhost:8080`，解决本地跨域。
- **Tailwind CSS v4**: 使用 `@tailwindcss/vite` 插件，无需 `tailwind.config.js`，配置写在 `src/style.css` 的 `@theme` 中。
- **路由守卫**: `router/index.ts` 中根据角色 (`admin` / `child`) 限制访问路径并动态重定向。
