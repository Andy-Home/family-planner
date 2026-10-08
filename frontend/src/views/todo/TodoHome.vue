<template>
  <div class="w-full space-y-4">
    <!-- 面包屑 -->
    <div class="flex items-center gap-2 text-sm text-gray-500">
      <router-link to="/" class="hover:text-purple-600">🏠 首页</router-link>
      <span>/</span>
      <span class="text-gray-700 font-medium">📝 待办事项</span>
    </div>

    <!-- 顶部统计 -->
    <div class="grid grid-cols-3 gap-3">
      <div class="bg-white rounded-2xl shadow-sm border border-gray-100 p-4 text-center">
        <div class="text-2xl font-bold text-purple-600">{{ stats.today }}</div>
        <div class="text-xs text-gray-500 mt-0.5">今日待办</div>
      </div>
      <div class="bg-white rounded-2xl shadow-sm border border-gray-100 p-4 text-center">
        <div class="text-2xl font-bold text-orange-500">{{ stats.pending }}</div>
        <div class="text-xs text-gray-500 mt-0.5">未完成</div>
      </div>
      <div class="bg-white rounded-2xl shadow-sm border border-gray-100 p-4 text-center">
        <div class="text-2xl font-bold text-green-500">{{ stats.completed }}</div>
        <div class="text-xs text-gray-500 mt-0.5">已完成</div>
      </div>
    </div>

    <!-- 快速添加 -->
    <div class="bg-white rounded-2xl shadow-sm border border-gray-100 p-4">
      <div class="flex items-center gap-2">
        <input v-model="quickTitle" type="text" placeholder="快速添加待办..." @keyup.enter="handleQuickAdd"
          class="flex-1 rounded-xl border-gray-200 focus:border-purple-400 focus:ring-2 focus:ring-purple-200 p-2.5 text-sm" />
        <button @click="openCreate"
          class="px-4 py-2.5 rounded-xl bg-purple-600 text-white text-sm font-medium hover:bg-purple-700 shadow-md flex items-center gap-1 flex-shrink-0">
          ➕ 详细添加
        </button>
      </div>
    </div>

    <!-- 今日待办 -->
    <div class="bg-white rounded-2xl shadow-sm border border-gray-100 p-4">
      <div class="flex items-center justify-between mb-3">
        <h2 class="text-lg font-bold flex items-center gap-2">
          <span>📌</span> 今日待办
        </h2>
        <router-link to="/todos/all" class="text-sm text-purple-600 hover:underline">
          查看全部 →
        </router-link>
      </div>

      <div v-if="store.loading" class="space-y-2">
        <TodoItemSkeleton v-for="i in 2" :key="i" />
      </div>
      <div v-else-if="todayTodos.length === 0" class="text-center py-8 text-gray-400 text-sm">
        <div class="text-3xl mb-2">🎉</div>
        <div>今天没有待办，享受一下吧！</div>
      </div>
      <TransitionGroup v-else tag="div" class="space-y-2" enter-active-class="transition duration-200 ease-out"
        enter-from-class="opacity-0 translate-y-2" enter-to-class="opacity-100 translate-y-0"
        leave-active-class="transition duration-150 ease-in absolute" leave-from-class="opacity-100"
        leave-to-class="opacity-0 -translate-x-4" move-class="transition duration-200">
        <TodoItem v-for="todo in todayTodos" :key="todo.ID" :todo="todo" :current-user-id="currentUserId"
          :family-users="familyUsers" @edit="openEdit" @toggle="handleToggle" @delete="handleDelete"/>
      </TransitionGroup>
    </div>

    <!-- 全部未完成 -->
    <div class="bg-white rounded-2xl shadow-sm border border-gray-100 p-4">
      <h2 class="text-lg font-bold flex items-center gap-2 mb-3">
        <span>📋</span> 全部未完成
      </h2>

      <div v-if="pendingTodos.length === 0" class="text-center py-6 text-gray-400 text-sm">
        没有未完成的待办
      </div>
      <div v-else class="space-y-2">
        <TodoItem v-for="todo in pendingTodos" :key="todo.ID" :todo="todo" :current-user-id="currentUserId"
          :family-users="familyUsers" @edit="openEdit" @toggle="handleToggle" @delete="handleDelete"/>
      </div>
    </div>

    <!-- 弹窗 -->
    <TodoEditModal v-model="showModal" :edit-target="editingTodo" :categories="store.categories" :tags="store.tags"
      :family-users="familyUsers" :current-user-id="currentUserId" :current-user-role="auth.user?.Role || 'member'"
      @save="handleSave" />
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'
import { useAuthStore } from '@/stores/auth'
import { useTodoStore } from '@/stores/todo'
import { listUsers, type User } from '@/api/auth'
import TodoItem from '@/components/TodoItem.vue'
import TodoEditModal from '@/components/TodoEditModal.vue'
import type { Todo } from '@/api/todo'
import { createTemplate } from '@/api/todo'
import { toast } from '@/composables/useToast'

const auth = useAuthStore()
const store = useTodoStore()

const familyUsers = ref<User[]>([])
const showModal = ref(false)
const editingTodo = ref<Todo | null>(null)
const quickTitle = ref('')

const currentUserId = computed(() => auth.user?.ID || 0)

const pendingTodos = computed(() => store.todos.filter(t => !t.Completed))

const todayTodos = computed(() => {
  const today = new Date()
  today.setHours(0, 0, 0, 0)
  const tomorrow = new Date(today)
  tomorrow.setDate(tomorrow.getDate() + 1)

  return pendingTodos.value.filter(t => {
    if (!t.DueDate) return false
    const due = new Date(t.DueDate)
    return due >= today && due < tomorrow
  })
})

const stats = computed(() => {
  const completed = store.todos.filter(t => t.Completed).length
  const pending = store.todos.filter(t => !t.Completed).length
  const today = todayTodos.value.length
  return { today, pending, completed }
})

async function loadAll() {
  await Promise.all([
    store.loadTodos({ status: 'all' }),
    store.loadCategories(),
    store.loadTags(),
  ])
}

async function loadFamilyUsers() {
  try {
    familyUsers.value = await listUsers()
  } catch (e) {
    console.error('加载家庭成员失败', e)
  }
}

function openCreate() {
  editingTodo.value = null
  showModal.value = true
}

function openEdit(todo: Todo) {
  editingTodo.value = todo
  showModal.value = true
}

async function handleSave(data: any, isTemplate?: boolean) {
  try {
    if (editingTodo.value) {
      await store.updateTodo(editingTodo.value.ID, data)
    } else if (isTemplate) {
      await createTemplate(data)
    } else {
      await store.createTodo(data)
    }
    showModal.value = false
    await loadAll()
  } catch (error: any) {
    toast.error('保存失败：' + (error.message || '未知错误'))
  }
}

async function handleToggle(todo: Todo) {
  try {
    await store.toggleComplete(todo)
    await loadAll()
  } catch (error: any) {
    toast.error('操作失败：' + (error.message || '未知错误'))
  }
}

async function handleDelete(todo: Todo) {
  if (!confirm(`确定删除「${todo.Title}」吗？`)) return
  try {
    await store.removeTodo(todo.ID)
    toast.success('已删除')
    // 刷新（removeTodo 已经从列表中移除，但如果需要刷新统计等，调用加载）
    await loadAll()
  } catch (error: any) {
    toast.error('删除失败：' + (error.message || '未知错误'))
  }
}

async function handleQuickAdd() {
  const title = quickTitle.value.trim()
  if (!title) return
  try {
    await store.createTodo({
      Title: title,
      Priority: 1,
      AssigneeID: currentUserId.value,
    })
    quickTitle.value = ''
    await loadAll()
  } catch (error: any) {
    toast.error('添加失败：' + (error.message || '未知错误'))
  }
}

onMounted(async () => {
  await Promise.all([loadAll(), loadFamilyUsers()])
})
</script>