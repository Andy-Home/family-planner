import api from './index'
import type { Child } from '@/types/child'

export const getChildren = () => {
    return api.get<Child[]>('/children')
}

export const createChild = (name: string) => {
    return api.post<Child>('/children', { Name: name })
}

export const deleteChild = (id: number) => {
    return api.delete(`/children/${id}`)
}