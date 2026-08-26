import axios from 'axios'

const api = axios.create({
  baseURL: '/api/v1', // Vite 代理转发到后端
  timeout: 10000,
})

// 响应拦截器：统一处理错误
api.interceptors.response.use(
  (response) => {
    const res = response.data
    // 如果后端返回的 code 不为 0，当作错误处理
    if (res.code !== undefined && res.code !== 0) {
      return Promise.reject(new Error(res.message || '请求失败'))
    }
    // ✅ 关键：直接返回 data 字段
    return res.data
  },
  (error) => {
    console.error('API Error:', error)
    return Promise.reject(error)
  }
)

export default api