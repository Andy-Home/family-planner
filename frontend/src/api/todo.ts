import api from './client'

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
  // query params 后端使用 snake_case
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

// ============ 请求 payload ============

export interface CreateTodoPayload {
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
  Items?: TodoItemPayload[]
}

export type UpdateTodoPayload = Partial<CreateTodoPayload>

export interface CreateCategoryPayload {
  Name: string
  Color?: string
  Icon?: string
  SortOrder?: number
  IsDefault?: boolean
}

export type UpdateCategoryPayload = Partial<CreateCategoryPayload>

export interface TagPayload {
  Name: string
  Color?: string
}

export interface CreateTemplatePayload {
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
  DefaultNote?: string
  TodoType?: string
  Exercises?: string[]
}

export interface PlanItemDiff {
  PlanItemID: number
  ExerciseName: string
  Level: number
  OldSets: number
  NewSets: number
  OldReps: number
  NewReps: number
}

export interface CompletePreviewResp {
  NeedConfirm: boolean
  Diff: PlanItemDiff[]
}

export interface ToggleItemResp {
  Completed: boolean
  NeedConfirm: boolean
  Diff: PlanItemDiff[]
}

// ============ 分类 ============

export const listCategories = () => api.get<TodoCategory[]>('/todo-categories')

export const createCategory = (data: CreateCategoryPayload) =>
  api.post<TodoCategory>('/todo-categories', data)

export const updateCategory = (id: number, data: UpdateCategoryPayload) =>
  api.put<void>(`/todo-categories/${id}`, data)

export const deleteCategory = (id: number) => api.delete<void>(`/todo-categories/${id}`)

// ============ 标签 ============

export const listTags = () => api.get<TodoTag[]>('/todo-tags')

export const createTag = (data: TagPayload) => api.post<TodoTag>('/todo-tags', data)

export const updateTag = (id: number, data: TagPayload) => api.put<void>(`/todo-tags/${id}`, data)

export const deleteTag = (id: number) => api.delete<void>(`/todo-tags/${id}`)

// ============ TODO ============

export const listTodos = (filter?: TodoFilter) =>
  api.get<Todo[]>('/todos', { params: filter ?? {} })

export const createTodo = (data: CreateTodoPayload) => api.post<Todo>('/todos', data)

export const getTodo = (id: number) => api.get<Todo>(`/todos/${id}`)

export const updateTodo = (id: number, data: UpdateTodoPayload) =>
  api.put<Todo>(`/todos/${id}`, data)

export const deleteTodo = (id: number) => api.delete<void>(`/todos/${id}`)

export const completeTodo = (todoId: number, data?: CompleteTodoReq) =>
  api.patch<void>(`/todos/${todoId}/complete`, data ?? {})

export const uncompleteTodo = (id: number) => api.patch<void>(`/todos/${id}/uncomplete`)

export const abandonTodo = (id: number) => api.patch<void>(`/todos/${id}/abandon`)

export const unabandonTodo = (id: number) => api.patch<void>(`/todos/${id}/unabandon`)

// 切换子任务状态
export const toggleTodoItem = (todoId: number, itemId: number) =>
  api.patch<ToggleItemResp>(`/todos/${todoId}/items/${itemId}/toggle`)

export const updateTodoItem = (todoId: number, itemId: number, data: Partial<TodoItemPayload>) =>
  api.put<void>(`/todos/${todoId}/items/${itemId}`, data)

export const getCompletePreview = (todoId: number) =>
  api.get<CompletePreviewResp>(`/todos/${todoId}/complete-preview`)

// ============ 模板 ============

export const listTemplates = () => api.get<TodoTemplate[]>('/todo-templates')

export const createTemplate = (data: CreateTemplatePayload) =>
  api.post<{ Template: TodoTemplate; Todo: Todo }>('/todo-templates', data)

export const updateTemplate = (id: number, data: Partial<TodoTemplate> & { TagIDs?: number[] }) =>
  api.put<TodoTemplate>(`/todo-templates/${id}`, data)

export const deleteTemplate = (id: number) => api.delete<void>(`/todo-templates/${id}`)

// ============ 附件 ============

export const listAttachments = (todoId: number) =>
  api.get<TodoAttachment[]>(`/todos/${todoId}/attachments`)

export const uploadAttachment = (todoId: number, file: File) => {
  const formData = new FormData()
  formData.append('file', file)
  // 不要手动设 Content-Type，浏览器会自动加 multipart boundary
  return api.post<TodoAttachment>(`/todos/${todoId}/attachments`, formData)
}

export const deleteAttachment = (todoId: number, attachmentId: number) =>
  api.delete<void>(`/todos/${todoId}/attachments/${attachmentId}`)

// 下载：走 client 实例，带 token、blob 响应、401 统一处理
export const downloadAttachment = async (attachmentId: number, fileName: string) => {
  const blob = await api.get<Blob>(`/attachments/${attachmentId}/download`, {
    responseType: 'blob',
  })
  const url = URL.createObjectURL(blob)
  const a = document.createElement('a')
  a.href = url
  a.download = fileName
  a.click()
  URL.revokeObjectURL(url)
}

export const reorderAttachments = (todoId: number, attachmentIds: number[]) =>
  api.put<void>(`/todos/${todoId}/attachments/reorder`, { AttachmentIDs: attachmentIds })

export interface CompleteTodoReq {
  UpdatePlanItemIDs?: number[]
}
