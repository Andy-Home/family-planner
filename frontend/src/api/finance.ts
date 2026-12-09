import api from './client'

// ==================== 账户相关 ====================

export interface Account {
  ID: number
  Name: string
  HolderID: number
  Group: 'dynamic_expense' | 'savings' | 'fixed_expense'
  CarrierType: string
  InitialBalance: number // 分
  Balance: number // 分
  UnallocatedBalance: number // 分
  AllowOverdraft: boolean
  IsActive: boolean
  Note: string
}

export interface CreateAccountPayload {
  Name: string
  HolderID: number
  Group: string
  CarrierType: string
  InitialBalance: number // 分
  AllowOverdraft: boolean
  Note?: string
}

export type UpdateAccountPayload = Omit<CreateAccountPayload, 'InitialBalance'> & {
  InitialBalance?: number
}

// ==================== 分类相关 ====================

export interface Category {
  ID: number
  Name: string
  Type: 'income' | 'expense'
  ExpenseGroup: 'fixed' | 'dynamic' | ''
  ParentID: number
  Icon: string
}

export interface CreateCategoryPayload {
  Name: string
  Type: 'income' | 'expense'
  ExpenseGroup?: string
  ParentID?: number
  Icon?: string
}

export interface UpdateCategoryPayload {
  Name: string
  ExpenseGroup: string
  Icon: string
}

// ==================== 交易流水与转账 ====================

export interface Transaction {
  ID: number
  AccountID: number
  CategoryID: number
  Type: 'income' | 'expense'
  Amount: number // 分
  Date: string
  Note: string
  IsReversed: boolean
  // 预加载的关联信息
  Account?: Account
  Category?: Category
}

export interface CreateTransactionPayload {
  AccountID: number
  CategoryID: number
  Type: 'income' | 'expense'
  Amount: number // 分
  Date: string
  Note?: string
}

export interface UpdateTransactionPayload {
  CategoryID: number
  Amount: number
  Date: string
  Note: string
}

export interface Transfer {
  ID: number
  FromAccountID: number
  ToAccountID: number
  Amount: number // 分
  Date: string
  Note: string
}

export interface CreateTransferPayload {
  FromAccountID: number
  ToAccountID: number
  Amount: number // 分
  Date: string
  Note?: string
}

// ==================== 储蓄计划 ====================

export interface Plan {
  ID: number
  Name: string
  TargetAmount: number // 分
  CurrentBalance: number // 分
  Progress: number // 百分比 (0-100)
  Priority: number
  Status: string
}

export interface CreatePlanPayload {
  Name: string
  TargetAmount: number // 分
  Priority: number
}

export interface UpdatePlanPayload {
  Name: string
  TargetAmount: number // 分
  Priority: number
}

export interface DepositWithdrawPayload {
  PlanID: number
  AccountID: number
  Amount: number // 分
  Reason?: string // 取出时必填
}

// ==================== API 方法 ====================

// --- 账户 ---
export const listAccounts = () => api.get<Account[]>('/finance/accounts')
export const createAccount = (data: CreateAccountPayload) => api.post('/finance/accounts', data)
export const updateAccount = (id: number, data: UpdateAccountPayload) =>
  api.put(`/finance/accounts/${id}`, data)
export const deleteAccount = (id: number) => api.delete(`/finance/accounts/${id}`)

// --- 分类 ---
export const listCategories = () => api.get<Category[]>('/finance/categories')
export const createCategory = (data: CreateCategoryPayload) => api.post('/finance/categories', data)
export const updateCategory = (id: number, data: UpdateCategoryPayload) =>
  api.put(`/finance/categories/${id}`, data)
export const deleteCategory = (id: number) => api.delete(`/finance/categories/${id}`)

// --- 交易与转账 ---
export const listTransactions = (accountId?: number) =>
  api.get<Transaction[]>('/finance/transactions', {
    params: accountId ? { account_id: accountId } : {},
  })
export const createTransaction = (data: CreateTransactionPayload) =>
  api.post('/finance/transactions', data)
export const updateTransaction = (id: number, data: UpdateTransactionPayload) =>
  api.put(`/finance/transactions/${id}`, data)
export const deleteTransaction = (id: number) => api.delete(`/finance/transactions/${id}`)

export const createTransfer = (data: CreateTransferPayload) => api.post('/finance/transfers', data)

// --- 储蓄计划 ---
export const listPlans = () => api.get<Plan[]>('/finance/plans')
export const createPlan = (data: CreatePlanPayload) => api.post('/finance/plans', data)
export const updatePlan = (id: number, data: UpdatePlanPayload) =>
  api.put(`/finance/plans/${id}`, data)
export const depositToPlan = (data: DepositWithdrawPayload) =>
  api.post('/finance/plans/deposit', data)
export const withdrawFromPlan = (data: DepositWithdrawPayload) =>
  api.post('/finance/plans/withdraw', data)
