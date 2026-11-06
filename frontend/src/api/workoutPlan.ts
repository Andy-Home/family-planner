import api from './client'

export interface WorkoutPlanItem {
  ID: number
  ExerciseName: string
  Level: number
  Sets: number
  Reps: number
  Unit: string
  Modifier: string
  SortOrder: number
}

export interface WorkoutPlan {
  ID: number
  UserID: number
  Name: string
  Frequency: string
  Active: boolean
  CategoryID: number
  Priority: number
  Items: WorkoutPlanItem[]
  CreatedAt: string
}

export interface CreatePlanItemPayload {
  ExerciseName: string
  Level: number
  Sets: number
  Reps: number
  Unit: string
  Modifier?: string
}

export interface CreateWorkoutPlanPayload {
  Name: string
  Frequency: string
  CategoryID?: number
  Priority?: number
  Items: CreatePlanItemPayload[]
}

export interface UpdatePlanItemPayload extends CreatePlanItemPayload {
  ID: number // 0 表示新增
}

export interface UpdateWorkoutPlanPayload {
  Name: string
  Frequency: string
  CategoryID?: number
  Priority?: number
  Active: boolean
  Items: UpdatePlanItemPayload[]
}

// ============ 计划管理 ============

export const listPlans = (includeInactive = false) =>
  api.get<WorkoutPlan[]>('/workouts/plans', {
    params: { include_inactive: includeInactive },
  })

export const getPlan = (id: number) => api.get<WorkoutPlan>(`/workouts/plans/${id}`)

export const createPlan = (data: CreateWorkoutPlanPayload) =>
  api.post<WorkoutPlan>('/workouts/plans', data)

export const updatePlan = (id: number, data: UpdateWorkoutPlanPayload) =>
  api.put<void>(`/workouts/plans/${id}`, data)

export const deletePlan = (id: number) => api.delete<void>(`/workouts/plans/${id}`)

// ============ 生成与排入 ============

export const enqueuePlan = (id: number, date: 'today' | 'tomorrow') =>
  api.post<void>(`/workouts/plans/${id}/enqueue`, { Date: date })

export const regenerateToday = (id: number) =>
  api.post<void>(`/workouts/plans/${id}/regenerate-today`)
