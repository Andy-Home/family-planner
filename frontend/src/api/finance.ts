import api from './client'

// ============ 类型定义 ============

export interface Account {
  ID: number
  Name: string
  HolderID: number
  Group: 'dynamic_expense' | 'savings' | 'fixed_expense'
  CarrierType: string
  InitialBalance: number
  Balance: number // 注意：后端返回的是 分
  AllowOverdraft: boolean
  IsActive: boolean
  Note: string
}

export interface CreateAccountPayload {
  Name: string
  HolderID: number
  Group: string
  CarrierType: string
  InitialBalance: number // 前端传 元
  AllowOverdraft: boolean
  Note?: string
}

export interface CreateTransactionPayload {
  AccountID: number
  CategoryID: number
  Type: 'income' | 'expense'
  Amount: number // 前端传 元
  Date: string
  Note?: string
}

export interface CreateTransferPayload {
  FromAccountID: number
  ToAccountID: number
  Amount: number // 前端传 元
  Date: string
  Note?: string
}

// ============ API 方法 ============

export const listAccounts = () => api.get<Account[]>('/finance/accounts')
export const createAccount = (data: CreateAccountPayload) => api.post('/finance/accounts', data)

export const createTransaction = (data: CreateTransactionPayload) =>
  api.post('/finance/transactions', data)
export const createTransfer = (data: CreateTransferPayload) => api.post('/finance/transfers', data)
