import api from './index'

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

export const createWorkout = (data: WorkoutSession) => {
  return api.post<WorkoutSession>('/workouts', data)
}

export const getWorkouts = (start: string, end: string) => {
  return api.get<WorkoutSession[]>('/workouts', { params: { start, end } })
}

export const getWorkout = (id: number) => {
  return api.get<WorkoutSession>(`/workouts/${id}`)
}

export const updateWorkout = (id: number, data: WorkoutSession) => {
  return api.put(`/workouts/${id}`, data)
}

export const deleteWorkout = (id: number) => {
  return api.delete(`/workouts/${id}`)
}

export interface TrendPoint {
  Date: string
  TotalScore: number
  TotalReps: number
  MaxLevel: number
}

export const getTrend = (exercise: string) => {
  return api.get<TrendPoint[]>('/workouts/trend', { params: { exercise } })
}

export const getMaxLevels = () => api.get<Record<string, number>>('/workouts/stats/max-levels')

export const getLastSets = (exerciseName: string) =>
  api.get<WorkoutSet[]>('/workouts/last-sets', { params: { exercise: exerciseName } })
