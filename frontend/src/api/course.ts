import api from './index'

export interface Course {
  ID: number
  ChildUserID: number
  ChildName: string
  CourseName: string
  CourseType: 'hourly' | 'period'   // 新增
  TotalHours: number
  RemainingHours: number
  PricePerHour: number
  PeriodStart: string | null         // 新增
  PeriodEnd: string | null           // 新增
  TotalPrice: number
  Teacher: string
  Location: string
  CreatedAt: string
  UpdatedAt: string
}

export interface CourseTransaction {
  ID: number
  CourseID: number
  ChangeAmount: number        // 正为增加，负为消耗
  TransactionType: string     // 'add', 'gift', 'consume'
  TransactionDate: string
  Note: string
  PaidAmount: number
  CreatedAt: string
}

export interface CourseVisit {
  ID: number
  CourseID: number
  ChildUserID: number
  VisitDate: string
  Note: string
  SourceType: string
  SourceID: number
  CreatedAt: string
}

export interface VisitStats {
  TotalVisits: number
  TotalDays: number
  RemainingDays: number
  ProgressPct: number
}

export const getCoursesByChild = (childUserId: number) => {
  return api.get<Course[]>('/courses', {
    params: { child_user_id: childUserId },
  })
}

export const getCourseDetail = (id: number) => {
  return api.get<Course>(`/courses/${id}`)
}

export const createCourse = (data: Partial<Course>) => {
  return api.post<Course>('/courses', data)
}

export const consumeHours = (id: number, consumeAmount: number, note: string, transactionDate?: string) => {
  return api.post<Course>(`/courses/${id}/consume`, {
    ConsumeAmount: consumeAmount,
    Note: note,
    TransactionDate: transactionDate,
  })
}

// 软删除（已有，使用 deleteCourse）
export const deleteCourse = (id: number) => api.delete(`/courses/${id}`)

// 恢复课程
export const restoreCourse = (id: number) => api.post(`/courses/${id}/restore`)

// 永久删除
export const forceDeleteCourse = (id: number) => api.delete(`/courses/${id}/force`)

// 列表（带过滤）
export const getCourses = (childUserId?: number, remaining?: string, type?: string) =>
  api.get<Course[]>('/courses', {
    params: {
      child_user_id: childUserId || undefined,
      remaining: remaining || undefined,
      type: type || undefined,
    },
  })
// 全部课程（供待确认页用）
export const listAllCourses = () => api.get<Course[]>('/courses/all')

// 批量创建
export const batchCreateCourse = (data: {
  ChildUserIDs: number[]
  CourseName: string
  TotalHours: number
  TotalPrice: number
  PricePerHour: number
  Teacher?: string
  Location?: string
}) => api.post<Course[]>('/courses/batch', data)

export const addHours = (
  id: number,
  addAmount: number,
  transType: string,
  paidAmount: number,
  note: string,
  transactionDate?: string
) => {
  return api.post<Course>(`/courses/${id}/add`, {
    AddAmount: addAmount,
    TransType: transType,
    PaidAmount: paidAmount,
    Note: note,
    TransactionDate: transactionDate,
  })
}

export const getTransactions = (id: number) => {
  return api.get<CourseTransaction[]>(`/courses/${id}/transactions`)
}

// 更新交易记录
export const updateTransaction = (
  courseId: number,
  txId: number,
  data: {
    ChangeAmount: number
    TransactionType: string
    TransactionDate: string
    Note: string
    PaidAmount: number
  }
) => {
  return api.put(`/courses/${courseId}/transactions/${txId}`, data)
}

// 删除交易记录（软删除）
export const deleteTransaction = (courseId: number, txId: number) => {
  return api.delete(`/courses/${courseId}/transactions/${txId}`)
}

// 恢复交易记录
export const restoreTransaction = (courseId: number, txId: number) => {
  return api.post(`/courses/${courseId}/transactions/${txId}/restore`)
}

// 打卡相关 API
export const checkIn = (courseId: number, data: { VisitDate?: string; Note?: string }) =>
  api.post<CourseVisit>(`/courses/${courseId}/check-in`, data)

export const listVisits = (courseId: number, limit = 100) =>
  api.get<CourseVisit[]>(`/courses/${courseId}/visits`, { params: { limit } })

export const deleteVisit = (courseId: number, visitId: number) =>
  api.delete(`/courses/${courseId}/visits/${visitId}`)

export const getVisitStats = (courseId: number) =>
  api.get<VisitStats>(`/courses/${courseId}/visits/stats`)