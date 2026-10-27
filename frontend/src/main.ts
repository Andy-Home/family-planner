import { createApp } from 'vue'
import { createPinia } from 'pinia'
import App from './App.vue'
import router from './router'
import './style.css'
import { setUnauthorizedHandler } from '@/api/client'

const app = createApp(App)
app.use(createPinia())
app.use(router)

// 401 时用 SPA 跳转，避免整页刷新；必须在 app.use(router) 之后
setUnauthorizedHandler(() => {
  const cur = router.currentRoute.value
  // 只跳登录页；注册页收到 401 也回登录
  if (cur.path !== '/login') {
    router.replace({ path: '/login', query: { redirect: cur.fullPath } })
  }
})

app.mount('#app')
