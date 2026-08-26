import api from './index'
import type { Course, CourseTransaction } from '@/types/course'

export const getCoursesByChild = (childName: string) => {
  return api.get<Course[]>('/courses', {
    params: { child_name: childName },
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