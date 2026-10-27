import { defineStore } from 'pinia'
import { ref } from 'vue'
import type { Todo, TodoCategory, TodoTag, TodoFilter } from '@/api/todo'
import * as todoApi from '@/api/todo'

export const useTodoStore = defineStore('todo', () => {
  const todos = ref<Todo[]>([])
  const categories = ref<TodoCategory[]>([])
  const tags = ref<TodoTag[]>([])
  const loading = ref(false)

  const loadTodos = async (filter?: TodoFilter) => {
    loading.value = true
    try {
      todos.value = await todoApi.listTodos(filter)
    } finally {
      loading.value = false
    }
  }

  const loadCategories = async () => {
    categories.value = await todoApi.listCategories()
  }

  const loadTags = async () => {
    tags.value = await todoApi.listTags()
  }

  const createTodo = async (data: Parameters<typeof todoApi.createTodo>[0]) => {
    const todo = await todoApi.createTodo(data)
    return todo
  }

  const updateTodo = async (id: number, data: Partial<Todo>) => {
    return todoApi.updateTodo(id, data)
  }

  const removeTodo = async (id: number) => {
    await todoApi.deleteTodo(id)
    todos.value = todos.value.filter((t) => t.ID !== id)
  }

  const toggleComplete = async (todo: Todo) => {
    if (todo.Completed) {
      await todoApi.uncompleteTodo(todo.ID)
    } else {
      await todoApi.completeTodo(todo.ID)
    }
  }

  return {
    todos,
    categories,
    tags,
    loading,
    loadTodos,
    loadCategories,
    loadTags,
    createTodo,
    updateTodo,
    removeTodo,
    toggleComplete,
  }
})
