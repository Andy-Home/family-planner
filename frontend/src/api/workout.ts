import api from './client'

export interface WorkoutSet {
  ID?: number
  SessionID?: number
  ExerciseName: string
  Level: number
  Sets: number
  Reps: number
  Unit: string
  Modifier: string
  OriginalText?: string
}

export interface WorkoutSession {
  ID?: number
  Date: string
  Note: string
  Sets: WorkoutSet[]
}

export interface TrendPoint {
  Date: string
  TotalScore: number
  TotalReps: number
  MaxLevel: number
}

// ============ 训练记录 ============

export const createWorkout = (data: WorkoutSession) =>
  api.post<WorkoutSession>('/workouts', data)

export const getWorkouts = (start: string, end: string) =>
  api.get<WorkoutSession[]>('/workouts', { params: { start, end } })

export const getWorkout = (id: number) => api.get<WorkoutSession>(`/workouts/${id}`)

export const updateWorkout = (id: number, data: WorkoutSession) =>
  api.put<void>(`/workouts/${id}`, data)

export const deleteWorkout = (id: number) => api.delete<void>(`/workouts/${id}`)

// ============ 统计 ============

export const getTrend = (exercise: string) =>
  api.get<TrendPoint[]>('/workouts/trend', { params: { exercise } })

export const getMaxLevels = () => api.get<Record<string, number>>('/workouts/stats/max-levels')

export const getLastSets = (exerciseName: string) =>
  api.get<WorkoutSet[]>('/workouts/last-sets', { params: { exercise: exerciseName } })