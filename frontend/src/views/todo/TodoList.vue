<template>
  <div class="w-full space-y-4">
    <!-- 面包屑 -->
    <div class="flex items-center gap-2 text-sm text-gray-500">
      <router-link to="/" class="hover:text-purple-600">🏠 首页</router-link>
      <span>/</span>
      <router-link to="/todos" class="hover:text-purple-600">📝 待办事项</router-link>
      <span>/</span>
      <span class="text-gray-700 font-medium">全部</span>
    </div>

    <!-- 筛选工具栏 -->
    <div class="bg-white rounded-2xl shadow-sm border border-gray-100 p-4">
      <div class="flex flex-wrap items-center gap-3">
        <!-- 状态 -->
        <div class="flex gap-1 bg-gray-100 rounded-xl p-1">
          <button v-for="s in statusOptions" :key="s.value" @click="filter.status = s.value" :class="[
            'px-3 py-1.5 rounded-lg text-sm font-medium transition',
            filter.status === s.value ? 'bg-white shadow text-purple-600' : 'text-gray-500 hover:text-gray-700',
          ]">
            {{ s.label }}
          </button>
        </div>

        <!-- 分类筛选 -->
        <select v-model.number="filter.category_id"
          class="rounded-xl border-gray-200 text-sm p-2 focus:border-purple-400 focus:ring-2 focus:ring-purple-200">
          <option :value="0">全部分类</option>
          <option v-for="c in store.categories" :key="c.ID" :value="c.ID">
            {{ c.Icon }} {{ c.Name }}
          </option>
        </select>

        <!-- 标签筛选 -->
        <select v-model.number="filter.tag_id"
          class="rounded-xl border-gray-200 text-sm p-2 focus:border-purple-400 focus:ring-2 focus:ring-purple-200">
          <option :value="0">全部标签</option>
          <option v-for="t in store.tags" :key="t.ID" :value="t.ID">#{{ t.Name }}</option>
        </select>

        <!-- 承担人筛选（管理员用） -->
        <select v-if="auth.user?.Role !== 'child'" v-model.number="filter.assignee_id"
          class="rounded-xl border-gray-200 text-sm p-2 focus:border-purple-400 focus:ring-2 focus:ring-purple-200">
          <option :value="0">全部承担人</option>
          <option v-for="u in familyUsers" :key="u.ID" :value="u.ID">{{ u.DisplayName }}</option>
        </select>

        <div class="flex-1"></div>

        <button @click="openCreate"
          class="px-4 py-2 rounded-xl bg-purple-600 text-white text-sm font-medium hover:bg-purple-700 shadow-md flex items-center gap-1">
          ➕ 新建待办
        </button>
      </div>
    </div>

    <!-- 列表 -->
    <div class="bg-white rounded-2xl shadow-sm border border-gray-100 p-4">
      <!-- 骨架屏 -->
      <div v-if="store.loading" class="space-y-2">
        <TodoItemSkeleton v-for="i in 4" :key="i" />
      </div>
      <!-- 空状态 -->
      <div v-else-if="store.todos.length === 0" class="text-center py-12 text-gray-400">
        <div class="text-4xl mb-2">📭</div>
        <div>没有符合条件的待办</div>
      </div>
      <!-- 列表 -->
      <TransitionGroup v-else tag="div" class="space-y-2" enter-active-class="transition duration-200 ease-out"
        enter-from-class="opacity-0 translate-y-2" enter-to-class="opacity-100 translate-y-0"
        leave-active-class="transition duration-150 ease-in absolute" leave-from-class="opacity-100"
        leave-to-class="opacity-0 -translate-x-4" move-class="transition duration-200">
        <TodoItem v-for="todo in store.todos" :key="todo.ID" :todo="todo" :current-user-id="currentUserId"
          :family-users="familyUsers" @edit="openEdit" @toggle="handleToggle" @delete="handleDelete" />
      </TransitionGroup>
    </div>

    <!-- 弹窗 -->
    <TodoEditModal v-model="showModal" :edit-target="editingTodo" :categories="store.categories" :tags="store.tags"
      :family-users="familyUsers" :current-user-id="currentUserId" :current-user-role="auth.user?.Role || 'member'"
      @save="handleSave" />
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, computed, watch, onMounted } from 'vue'
import { useAuthStore } from '@/stores/auth'
import { useTodoStore } from '@/stores/todo'
import { listUsers, type User } from '@/api/auth'
import TodoItem from '@/components/TodoItem.vue'
import TodoEditModal from '@/components/TodoEditModal.vue'
import TodoItemSkeleton from '@/components/TodoItemSkeleton.vue'
import { toast } from '@/composables/useToast'
import type { Todo } from '@/api/todo'
import { createTemplate } from '@/api/todo'


const auth = useAuthStore()
const store = useTodoStore()

const familyUsers = ref<User[]>([])
const showModal = ref(false)
const editingTodo = ref<Todo | null>(null)

const currentUserId = computed(() => auth.user?.ID || 0)

const statusOptions = [
  { value: 'all', label: '全部' },
  { value: 'pending', label: '未完成' },
  { value: 'completed', label: '已完成' },
] as const

const filter = reactive({
  status: 'all' as 'all' | 'pending' | 'completed',
  category_id: 0,
  tag_id: 0,
  assignee_id: 0,
})

async function loadList() {
  await store.loadTodos({
    status: filter.status,
    category_id: filter.category_id || undefined,
    tag_id: filter.tag_id || undefined,
    assignee_id: filter.assignee_id || undefined,
    view: 'own',
  })
}

watch(filter, loadList, { deep: true })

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
      toast.success('已更新')
    } else if (isTemplate) {
      await createTemplate(data)
      toast.success('重复任务已创建')
    } else {
      await store.createTodo(data)
      toast.success('已创建')
    }
    showModal.value = false
    await loadList()
  } catch (error: any) {
    toast.error('保存失败：' + (error.message || '未知错误'))
  }
}

async function handleToggle(todo: Todo) {
  try {
    await store.toggleComplete(todo)
    toast.success(todo.Completed ? '已取消完成' : '已完成')
    await loadList()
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
    await loadList() 
  } catch (error: any) {
    toast.error('删除失败：' + (error.message || '未知错误'))
  }
}

onMounted(async () => {
  await Promise.all([
    loadList(),
    store.loadCategories(),
    store.loadTags(),
    listUsers().then(u => { familyUsers.value = u }).catch(() => { }),
  ])
})
</script>