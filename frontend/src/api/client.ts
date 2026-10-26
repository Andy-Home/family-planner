import axios, {
    AxiosError,
    type InternalAxiosRequestConfig,
} from 'axios'

// ---------- token 物理存储唯一入口 ----------
export const TOKEN_KEY = 'family_token'

export function getStoredToken(): string | null {
    return localStorage.getItem(TOKEN_KEY)
}
export function setStoredToken(token: string) {
    localStorage.setItem(TOKEN_KEY, token)
}
export function clearStoredToken() {
    localStorage.removeItem(TOKEN_KEY)
}

// ---------- 响应包 / 错误 ----------
export interface ApiEnvelope<T = unknown> {
    code: number
    message?: string
    data: T
}

export class ApiError extends Error {
    readonly status?: number
    readonly code?: number
    readonly raw?: unknown

    constructor(message: string, opts: { status?: number; code?: number; raw?: unknown } = {}) {
        super(message)
        this.name = 'ApiError'
        this.status = opts.status
        this.code = opts.code
        this.raw = opts.raw
    }
}

// ---------- 401 处理：默认兜底，main.ts 用 router 覆盖 ----------
type UnauthorizedHandler = () => void

let onUnauthorized: UnauthorizedHandler = () => {
    const { pathname, search } = window.location
    if (pathname !== '/login' && pathname !== '/register') {
        window.location.assign(`/login?redirect=${encodeURIComponent(pathname + search)}`)
    }
}

export function setUnauthorizedHandler(fn: UnauthorizedHandler) {
    onUnauthorized = fn
}

let handlingUnauthorized = false
function triggerUnauthorized() {
    if (handlingUnauthorized) return
    handlingUnauthorized = true
    clearStoredToken()
    onUnauthorized()
    setTimeout(() => {
        handlingUnauthorized = false
    }, 1000)
}

// ---------- axios 实例 ----------
const api = axios.create({
    baseURL: '/api/v1',
    timeout: 15_000,
})

api.interceptors.request.use((config: InternalAxiosRequestConfig) => {
    const token = getStoredToken()
    if (token) config.headers.Authorization = `Bearer ${token}`
    return config
})

api.interceptors.response.use(
    (response) => {
        // 二进制/流式响应：不解包
        const rt = response.config.responseType
        if (rt === 'blob' || rt === 'arraybuffer' || rt === 'stream') {
            return response.data
        }

        // 204 / 空响应
        if (response.status === 204 || response.data == null || response.data === '') {
            return undefined
        }

        // 成功响应解包：兼容 { code, data } 包装
        const res = response.data as ApiEnvelope
        if (res && typeof res === 'object' && 'code' in res) {
            if (res.code !== 0) {
                throw new ApiError(res.message || '请求失败', {
                    status: response.status,
                    code: res.code,
                    raw: res,
                })
            }
            return res.data
        }

        // 非包装格式，原样返回
        return response.data
    },
    (error: AxiosError<ApiEnvelope>) => {
        // 主动取消的请求：原样抛出，不弹错
        if (axios.isCancel(error)) {
            return Promise.reject(error)
        }

        const status = error.response?.status
        const body = error.response?.data
        const message = body?.message || error.message || '网络错误'

        if (status === 401) {
            triggerUnauthorized()
        }

        return Promise.reject(
            new ApiError(message, { status, code: body?.code, raw: body ?? error }),
        )
    },
)

// 让所有请求方法直接返回业务数据
declare module 'axios' {
  export interface AxiosInstance {
    <T = unknown>(config: import('axios').AxiosRequestConfig): Promise<T>
    request<T = unknown>(config: import('axios').AxiosRequestConfig): Promise<T>
    get<T = unknown>(url: string, config?: import('axios').AxiosRequestConfig): Promise<T>
    delete<T = unknown>(url: string, config?: import('axios').AxiosRequestConfig): Promise<T>
    head<T = unknown>(url: string, config?: import('axios').AxiosRequestConfig): Promise<T>
    options<T = unknown>(url: string, config?: import('axios').AxiosRequestConfig): Promise<T>
    post<T = unknown>(url: string, data?: unknown, config?: import('axios').AxiosRequestConfig): Promise<T>
    put<T = unknown>(url: string, data?: unknown, config?: import('axios').AxiosRequestConfig): Promise<T>
    patch<T = unknown>(url: string, data?: unknown, config?: import('axios').AxiosRequestConfig): Promise<T>
  }
}

export default api