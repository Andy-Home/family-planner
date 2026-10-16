import api from './index'

export interface FragmentType {
  ID: number
  Name: string
  Icon: string
  Color: string
  IconURL: string
  CreatedAt: string
}

export interface FragmentRule {
  ID: number
  TodoTemplateID: number
  FragmentTypeID: number
  AmountPerCompletion: number
  CreatedAt: string
}

export interface FragmentLog {
  ID: number
  ChildUserID: number
  FragmentTypeID: number
  Amount: number
  SourceType: string
  SourceID: number
  Note: string
  CreatedAt: string
}

export interface FragmentBalance {
  TypeID: number
  Name: string
  Icon: string
  IconURL: string
  Color: string
  Amount: number
}

// 碎片类型
export const listFragmentTypes = () => api.get<FragmentType[]>('/fragment-types')
export const createFragmentType = (data: { Name: string; Icon?: string; IconURL?: string; Color?: string }) =>
  api.post<FragmentType>('/fragment-types', data)
export const updateFragmentType = (id: number, data: { Name: string; Icon?: string; IconURL?: string; Color?: string }) =>
  api.put(`/fragment-types/${id}`, data)
export const deleteFragmentType = (id: number) => api.delete(`/fragment-types/${id}`)

// 碎片规则
export const listFragmentRules = () => api.get<FragmentRule[]>('/fragment-rules')
export const createFragmentRule = (data: {
  TodoTemplateID: number
  FragmentTypeID: number
  AmountPerCompletion?: number
}) => api.post<FragmentRule>('/fragment-rules', data)
export const updateFragmentRule = (id: number, data: {
  TodoTemplateID: number
  FragmentTypeID: number
  AmountPerCompletion?: number
}) => api.put(`/fragment-rules/${id}`, data)
export const deleteFragmentRule = (id: number) => api.delete(`/fragment-rules/${id}`)

// 余额与流水
export const getFragmentBalances = (childUserId: number) =>
  api.get<FragmentBalance[]>('/fragments/balances', { params: { child_user_id: childUserId } })
export const getFragmentLogs = (childUserId: number, typeId?: number, limit = 50) =>
  api.get<FragmentLog[]>('/fragments/logs', {
    params: { child_user_id: childUserId, type_id: typeId || 0, limit },
  })

export const awardFragment = (data: {
  ChildUserID: number
  FragmentTypeID: number
  Amount: number
  Note?: string
}) => api.post<FragmentLog>('/fragments/award', data)