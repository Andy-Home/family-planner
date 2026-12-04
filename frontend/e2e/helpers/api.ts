import { type APIRequestContext, expect } from '@playwright/test'
import fs from 'fs'

export const API_BASE = process.env.API_BASE || 'http://localhost:3000'

/** 从 Playwright storageState 文件里读 localStorage 的 family_token */
export function getTokenFromState(file: string): string {
  const state = JSON.parse(fs.readFileSync(file, 'utf-8'))
  for (const origin of state.origins || []) {
    const found = (origin.localStorage || []).find(
      (item: { name: string; value: string }) => item.name === 'family_token',
    )
    if (found?.value) return found.value
  }
  throw new Error(`未在 ${file} 中找到 family_token，请确认已生成登录态`)
}

/** GET，解包 {code, data} → 返回 data */
export async function apiGet<T>(
  request: APIRequestContext,
  token: string,
  path: string,
): Promise<T> {
  const res = await request.get(`${API_BASE}${path}`, {
    headers: { Authorization: `Bearer ${token}` },
  })
  expect(res.ok(), `GET ${path} 失败: ${res.status()} ${await res.text()}`).toBeTruthy()
  const body = await res.json()
  return (body.data ?? body) as T
}

/** POST，解包 {code, data} → 返回 data */
export async function apiPost<T = unknown>(
  request: APIRequestContext,
  token: string,
  path: string,
  data: unknown,
): Promise<T> {
  const res = await request.post(`${API_BASE}${path}`, {
    headers: { Authorization: `Bearer ${token}` },
    data,
  })
  expect(res.ok(), `POST ${path} 失败: ${res.status()} ${await res.text()}`).toBeTruthy()
  const body = await res.json()
  return (body.data ?? body) as T
}

/** 取家庭里第一个孩子用户 */
export async function firstChild(request: APIRequestContext, token: string) {
  const users = await apiGet<Array<{ ID: number; Role: string; DisplayName: string }>>(
    request,
    token,
    '/api/v1/users',
  )
  const child = users.find((u) => u.Role === 'child')
  if (!child) throw new Error('家庭里没有孩子用户')
  return child
}

/** 找或创建碎片类型（返回第一个可用的） */
export async function ensureFragmentType(request: APIRequestContext, token: string) {
  type FragType = { ID: number; Name: string; Icon: string }
  const types = await apiGet<FragType[]>(request, token, '/api/v1/fragment-types')
  if (types.length > 0) return types[0]
  return apiPost<FragType>(request, token, '/api/v1/fragment-types', {
    Name: `E2E碎片_${Date.now()}`,
    Icon: '💎',
    Color: '#7c3aed',
  })
}
