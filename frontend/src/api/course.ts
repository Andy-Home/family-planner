import api from './client'

// ============ 类型 ============

export type CourseType = 'hourly' | 'period'

export interface Course {
  ID: number
  ChildUserID: number
  ChildName: string
  CourseName: string
  CourseType: CourseType
  TotalHours: number
  RemainingHours: number
  PricePerHour: number
  PeriodStart: string | null
  PeriodEnd: string | null
  TotalPrice: number
  Teacher: string
  Location: string
  CreatedAt: string
  UpdatedAt: string
}

export interface CourseTransaction {
  ID: number
  CourseID: number
  ChangeAmount: number
  // 后端可能返回 add/gift/consume 等；业务可能变动，暂不收紧为字面量联合
  TransactionType: string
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

// ============ 请求 payload ============

// 排除后端生成字段；当前无独立调用方，先保守处理
export type CreateCoursePayload = Partial<
  Omit<Course, 'ID' | 'CreatedAt' | 'UpdatedAt' | 'ChildName'>
>

export interface BatchCreateCoursePayload {
  ChildUserIDs: number[]
  CourseName: string
  TotalHours: number
  TotalPrice: number
  PricePerHour: number
  Teacher?: string
  Location?: string
}

export interface UpdateTransactionPayload {
  ChangeAmount: number
  TransactionType: string
  TransactionDate: string
  Note: string
  PaidAmount: number
}

export interface CheckInPayload {
  VisitDate?: string
  Note?: string
}

export interface ConsumeHoursPayload {
  ConsumeAmount: number
  Note: string
  TransactionDate?: string
}

export interface AddHoursPayload {
  AddAmount: number
  TransType: string
  PaidAmount: number
  Note: string
  TransactionDate?: string
}

// ============ 课程 ============

export const getCoursesByChild = (childUserId: number) =>
  api.get<Course[]>('/courses', { params: { child_user_id: childUserId } })

export const getCourseDetail = (id: number) => api.get<Course>(`/courses/${id}`)

export const createCourse = (data: CreateCoursePayload) => api.post<Course>('/courses', data)

// 消耗课时（对象参数）
export const consumeHours = (id: number, data: ConsumeHoursPayload) =>
  api.post<Course>(`/courses/${id}/consume`, data)

// 软删除
export const deleteCourse = (id: number) => api.delete<void>(`/courses/${id}`)

// 恢复课程
export const restoreCourse = (id: number) => api.post<void>(`/courses/${id}/restore`)

// 永久删除
export const forceDeleteCourse = (id: number) => api.delete<void>(`/courses/${id}/force`)

// 列表（带过滤）
export const getCourses = (childUserId?: number, remaining?: string, type?: CourseType) =>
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
export const batchCreateCourse = (data: BatchCreateCoursePayload) =>
  api.post<Course[]>('/courses/batch', data)

// 增加课时（对象参数）
export const addHours = (id: number, data: AddHoursPayload) =>
  api.post<Course>(`/courses/${id}/add`, data)

export const getTransactions = (id: number) =>
  api.get<CourseTransaction[]>(`/courses/${id}/transactions`)

export const updateTransaction = (
  courseId: number,
  txId: number,
  data: UpdateTransactionPayload,
) => api.put<void>(`/courses/${courseId}/transactions/${txId}`, data)

export const deleteTransaction = (courseId: number, txId: number) =>
  api.delete<void>(`/courses/${courseId}/transactions/${txId}`)

// 恢复交易记录
export const restoreTransaction = (courseId: number, txId: number) =>
  api.post<void>(`/courses/${courseId}/transactions/${txId}/restore`)

// ============ 打卡 ============

export const checkIn = (courseId: number, data: CheckInPayload) =>
  api.post<CourseVisit>(`/courses/${courseId}/check-in`, data)

export const listVisits = (courseId: number, limit = 100) =>
  api.get<CourseVisit[]>(`/courses/${courseId}/visits`, { params: { limit } })

export const deleteVisit = (courseId: number, visitId: number) =>
  api.delete<void>(`/courses/${courseId}/visits/${visitId}`)

export const getVisitStats = (courseId: number) =>
  api.get<VisitStats>(`/courses/${courseId}/visits/stats`)