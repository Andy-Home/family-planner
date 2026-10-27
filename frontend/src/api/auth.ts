import api from './index'

export interface User {
  ID: number
  FamilyID: number
  Username: string
  DisplayName: string
  Role: 'admin' | 'member' | 'viewer' | 'child'
  Permissions: string
}

export interface AuthResponse {
  Token: string
  User: User
}

export interface MeResponse {
  User: User
  Permissions: string[]
}

export const login = (username: string, password: string) =>
  api.post<AuthResponse>('/auth/login', { Username: username, Password: password })

export const register = (data: {
  FamilyName: string
  Username: string
  Password: string
  DisplayName: string
}) => api.post<AuthResponse>('/auth/register', data)

export const getMe = () => api.get<MeResponse>('/auth/me')

// 用户管理
export const listUsers = (role?: string) => {
  return api.get<User[]>('/users', { params: role ? { role } : {} })
}

export const createUser = (data: {
  Username: string
  Password: string
  DisplayName: string
  Role: string
  Permissions?: string[]
}) => api.post<User>('/users', data)

export const updateUser = (
  id: number,
  data: { DisplayName?: string; Role?: string; Permissions?: string[]; Password?: string },
) => api.put(`/users/${id}`, data)

export const deleteUser = (id: number) => api.delete(`/users/${id}`)
