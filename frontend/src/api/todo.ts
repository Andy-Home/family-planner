import api from './index'

// ============ 类型 ============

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
  Category?: TodoCategory | null
  Tags?: TodoTag[] | null
  CreatedAt: string
  UpdatedAt: string
}

export interface TodoFilter {
  status?: 'all' | 'pending' | 'completed'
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
  TagIDsJSON: string
  Active: boolean
  CreatedAt: string
  UpdatedAt: string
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
}) => api.post<Todo>('/todos', data)

export const getTodo = (id: number) => api.get<Todo>(`/todos/${id}`)

export const updateTodo = (id: number, data: Partial<Todo>) =>
  api.put(`/todos/${id}`, data)

export const deleteTodo = (id: number) => api.delete(`/todos/${id}`)

export const completeTodo = (id: number) => api.patch(`/todos/${id}/complete`)

export const uncompleteTodo = (id: number) => api.patch(`/todos/${id}/uncomplete`)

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
  StartDate?: string | null
}) => api.post<{ Template: TodoTemplate; Todo: Todo }>('/todo-templates', data)

export const updateTemplate = (id: number, data: Partial<TodoTemplate> & { TagIDs?: number[] }) =>
  api.put(`/todo-templates/${id}`, data)

export const deleteTemplate = (id: number) => api.delete(`/todo-templates/${id}`)