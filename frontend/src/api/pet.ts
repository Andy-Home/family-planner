import api from './client'

export interface PetSpecies {
  ID: number
  Code: string
  Name: string
  Description: string
  AnimationConfig: string
  SlotPositions: string
  ThumbnailURL: string
  FallbackEmoji: string
  UnlockCost: number
  Active: boolean
}

export interface PetEquipment {
  Slot: string
  DecorationID: number
  Decoration?: PetDecoration
}

export interface Pet {
  ID: number
  SpeciesID: number
  Name: string
  Level: number
  Exp: number
  ExpToNext: number
  Hunger: number
  Mood: number
  LastFedAt: string | null
  LastPlayedAt: string | null
  Species?: PetSpecies
  Equipment?: PetEquipment[]
}

export interface PetDecoration {
  ID: number
  Code: string
  Name: string
  Category: string
  ImageURL: string
  UnlockCost: number
  UnlockLevel: number
  Owned: boolean
  Equipped: boolean
}

export interface PetInventory {
  ID: number
  DecorationID: number
  Decoration: PetDecoration
  AcquiredAt: string
}

export interface PetActionLog {
  ID: number
  PetID: number
  UserID: number
  ActionType: string
  CostPoints: number
  Note: string
  CreatedAt: string
}

// ============ 用户端 ============

export const listSpecies = () => api.get<PetSpecies[]>('/pet/species')
export const getPet = () => api.get<Pet>('/pet')
export const adoptPet = (data: { SpeciesID: number; Name: string }) =>
  api.post<Pet>('/pet/adopt', data)
export const renamePet = (id: number, data: { Name: string }) => api.patch(`/pet/${id}`, data)
export const feedPet = (id: number) => api.post(`/pet/${id}/feed`)
export const playPet = (id: number) => api.post(`/pet/${id}/play`)
export const getPetLogs = (id: number) => api.get<PetActionLog[]>(`/pet/${id}/logs`)

export const listDecorations = () => api.get<PetDecoration[]>('/pet/decorations')
export const buyDecoration = (id: number) => api.post(`/pet/decorations/${id}/buy`)
export const getInventory = () => api.get<PetInventory[]>('/pet/inventory')
export const equipDecoration = (petId: number, data: { DecorationID: number }) =>
  api.post(`/pet/${petId}/equip`, data)
export const unequipDecoration = (petId: number, data: { Slot: string }) =>
  api.post(`/pet/${petId}/unequip`, data)

// ============ 管理端 ============

export const adminListSpecies = () => api.get<PetSpecies[]>('/pet/admin/species')
export const adminCreateSpecies = (data: Omit<PetSpecies, 'ID' | 'Active'>) =>
  api.post<PetSpecies>('/pet/admin/species', data)
export const adminUpdateSpecies = (id: number, data: Partial<PetSpecies>) =>
  api.put(`/pet/admin/species/${id}`, data)
export const adminDeleteSpecies = (id: number) => api.delete(`/pet/admin/species/${id}`)

export const adminListDecorations = () => api.get<PetDecoration[]>('/pet/admin/decorations')
export const adminCreateDecoration = (data: {
  Code: string
  Name: string
  Category: string
  ImageURL: string
  UnlockCost: number
  UnlockLevel: number
}) => api.post<PetDecoration>('/pet/admin/decorations', data)
export const adminUpdateDecoration = (id: number, data: Partial<PetDecoration>) =>
  api.put(`/pet/admin/decorations/${id}`, data)
export const adminDeleteDecoration = (id: number) => api.delete(`/pet/admin/decorations/${id}`)
