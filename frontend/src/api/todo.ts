import type { StringLiteralType } from 'typescript'
import api from './index'

// ============ 类型 ============

export interface TodoItemPayload {
  Title: string
  Metadata?: string
}

export interface TodoItem {
  ID: number
  TodoID: number
  Title: string
  Completed: boolean
  CompletedAt: string | null
  SortOrder: number
  Metadata: string
}

export interface TodoCategory {
  ID: number
  Name: string
  Color: string
  Icon: string
  SortOrder: number
  IsDefault: boolean
  CreatedAt?: string
  UpdatedAt?: string
}

export interface TodoTag {
  ID: number
  Name: string
  Color: string
  CreatedAt?: string
}

export interface Todo {
  ID: number
  FamilyID: number
  CreatorID: number
  AssigneeID: number
  TemplateID: number
  Title: string
  Description: string
  CategoryID: number
  Priority: number
  DueDate: string | null
  Completed: boolean
  CompletedAt: string | null
  Abandoned: boolean
  AbandonedAt: string | null
  PointsPerCompletion: number
  IsCourseTask: boolean
  LinkedCourseID: number
  DefaultNote: string
  TodoType: string 
  HasAttachment?: boolean
  Template?: TodoTemplate | null
  Category?: TodoCategory | null
  Tags?: TodoTag[] | null
  Items?: TodoItem[]
  CreatedAt: string
  UpdatedAt: string
}
export interface TodoFilter {
  status?: 'all' | 'pending' | 'completed' | 'abandoned'
  category_id?: number
  tag_id?: number
  assignee_id?: number
  start_date?: string
  end_date?: string
  view?: 'own' | 'assignee'
}

export interface TodoTemplate {
  ID: number
  CreatorID: number
  AssigneeID: number
  Title: string
  Description: string
  CategoryID: number
  Priority: number
  RepeatType: string
  RepeatInterval: number
  RepeatDaysOfWeek: string
  RepeatDaysOfMonth: string
  PointsPerCompletion: number
  IsCourseTask: boolean
  LinkedCourseID: number
  DefaultNote: string
  TagIDsJSON: string
  Active: boolean
  CreatedAt: string
  UpdatedAt: string
}

export interface TodoAttachment {
  ID: number
  TodoID: number
  FamilyID: number
  FileName: string
  FilePath: string
  FileSize: number
  MimeType: string
  UploadedBy: number
  CreatedAt: string
}

// ============ 分类 ============

export const listCategories = () => api.get<TodoCategory[]>('/todo-categories')

export const createCategory = (data: Partial<TodoCategory>) =>
  api.post<TodoCategory>('/todo-categories', data)

export const updateCategory = (id: number, data: Partial<TodoCategory>) =>
  api.put(`/todo-categories/${id}`, data)

export const deleteCategory = (id: number) => api.delete(`/todo-categories/${id}`)

// ============ 标签 ============

export const listTags = () => api.get<TodoTag[]>('/todo-tags')

export const createTag = (data: { Name: string; Color?: string }) =>
  api.post<TodoTag>('/todo-tags', data)

export const updateTag = (id: number, data: { Name: string; Color?: string }) =>
  api.put<TodoTag>(`/todo-tags/${id}`, data)

export const deleteTag = (id: number) => api.delete(`/todo-tags/${id}`)

// ============ TODO ============

export const listTodos = (filter?: TodoFilter) =>
  api.get<Todo[]>('/todos', { params: filter || {} })

export const createTodo = (data: {
  Title: string
  Description?: string
  CategoryID?: number
  Priority: number
  DueDate?: string | null
  AssigneeID: number
  TagIDs?: number[]
  PointsPerCompletion?: number
  IsCourseTask?: boolean
  LinkedCourseID?: number
  DefaultNote?: string
  TodoType?: string
}) => api.post<Todo>('/todos', data)

export const getTodo = (id: number) => api.get<Todo>(`/todos/${id}`)

export const updateTodo = (id: number, data: Partial<Todo>) =>
  api.put(`/todos/${id}`, data)

export const deleteTodo = (id: number) => api.delete(`/todos/${id}`)

export const completeTodo = (id: number) => api.patch(`/todos/${id}/complete`)

export const uncompleteTodo = (id: number) => api.patch(`/todos/${id}/uncomplete`)

export const abandonTodo = (id: number) => api.patch(`/todos/${id}/abandon`)

export const unabandonTodo = (id: number) => api.patch(`/todos/${id}/unabandon`)

// 切换子任务状态
export const toggleTodoItem = (todoId: number, itemId: number) => 
  api.patch(`/todos/${todoId}/items/${itemId}/toggle`)

export const updateTodoItem = (todoId: number, itemId: number, data: { Title?: string; Metadata?: string }) =>
  api.put(`/todos/${todoId}/items/${itemId}`, data)

// ============ 模板 ============

export const listTemplates = () => api.get<TodoTemplate[]>('/todo-templates')

export const createTemplate = (data: {
  Title: string
  Description?: string
  CategoryID?: number
  Priority: number
  AssigneeID: number
  TagIDs?: number[]
  RepeatType: string
  RepeatInterval?: number
  RepeatDaysOfWeek?: string
  RepeatDaysOfMonth?: string
  StartDate?: string | null
  PointsPerCompletion?: number
  IsCourseTask?: boolean
  LinkedCourseID?: number
  DefaultNote?: StringLiteralType
  TodoType?: string
  Exercises?: string[]
}) => api.post<{ Template: TodoTemplate; Todo: Todo }>('/todo-templates', data)

export const updateTemplate = (id: number, data: Partial<TodoTemplate> & { TagIDs?: number[] }) =>
  api.put(`/todo-templates/${id}`, data)

export const deleteTemplate = (id: number) => api.delete(`/todo-templates/${id}`)

// ============ 附件 ============

export const listAttachments = (todoId: number) =>
  api.get<TodoAttachment[]>(`/todos/${todoId}/attachments`)

export const uploadAttachment = (todoId: number, file: File) => {
  const formData = new FormData()
  formData.append('file', file)
  return api.post<TodoAttachment>(`/todos/${todoId}/attachments`, formData, {
    headers: { 'Content-Type': 'multipart/form-data' },
  })
}

export const deleteAttachment = (todoId: number, attachmentId: number) =>
  api.delete(`/todos/${todoId}/attachments/${attachmentId}`)

// 下载：用 fetch 带 token，返回 Blob URL
export const downloadAttachment = async (attachmentId: number, fileName: string) => {
  const token = localStorage.getItem('family_token')
  const res = await fetch(`/api/v1/attachments/${attachmentId}/download`, {
    headers: token ? { Authorization: `Bearer ${token}` } : {},
  })
  if (!res.ok) throw new Error('下载失败')
  const blob = await res.blob()
  const url = URL.createObjectURL(blob)
  const a = document.createElement('a')
  a.href = url
  a.download = fileName
  a.click()
  URL.revokeObjectURL(url)
}