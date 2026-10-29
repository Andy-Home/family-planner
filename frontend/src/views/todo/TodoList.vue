<template>
  <div class="w-full space-y-4">
    <!-- 面包屑 -->
    <div class="flex items-center gap-2 text-sm text-gray-500">
      <router-link
        to="/"
        class="hover:text-purple-600"
      >
        🏠 首页
      </router-link>
      <span>/</span>
      <router-link
        to="/todos"
        class="hover:text-purple-600"
      >
        📝 待办事项
      </router-link>
      <span>/</span>
      <span class="text-gray-700 font-medium">全部</span>
    </div>

    <!-- 筛选工具栏 -->
    <div class="bg-white rounded-2xl shadow-sm border border-gray-100 p-4">
      <div class="flex flex-wrap items-center gap-3">
        <!-- 状态 -->
        <div class="flex gap-1 bg-gray-100 rounded-xl p-1">
          <button
            v-for="s in statusOptions"
            :key="s.value"
            :class="[
              'px-3 py-1.5 rounded-lg text-sm font-medium transition',
              filter.status === s.value
                ? 'bg-white shadow text-purple-600'
                : 'text-gray-500 hover:text-gray-700',
            ]"
            @click="filter.status = s.value"
          >
            {{ s.label }}
          </button>
        </div>

        <!-- 分类筛选 -->
        <select
          v-model.number="filter.category_id"
          class="rounded-xl border-gray-200 text-sm p-2 focus:border-purple-400 focus:ring-2 focus:ring-purple-200"
        >
          <option :value="0">
            全部分类
          </option>
          <option
            v-for="c in store.categories"
            :key="c.ID"
            :value="c.ID"
          >
            {{ c.Icon }} {{ c.Name }}
          </option>
        </select>

        <!-- 标签筛选 -->
        <select
          v-model.number="filter.tag_id"
          class="rounded-xl border-gray-200 text-sm p-2 focus:border-purple-400 focus:ring-2 focus:ring-purple-200"
        >
          <option :value="0">
            全部标签
          </option>
          <option
            v-for="t in store.tags"
            :key="t.ID"
            :value="t.ID"
          >
            #{{ t.Name }}
          </option>
        </select>

        <!-- 承担人筛选（管理员用） -->
        <select
          v-if="auth.user?.Role !== 'child'"
          v-model.number="filter.assignee_id"
          class="rounded-xl border-gray-200 text-sm p-2 focus:border-purple-400 focus:ring-2 focus:ring-purple-200"
        >
          <option :value="0">
            全部承担人
          </option>
          <option
            v-for="u in familyUsers"
            :key="u.ID"
            :value="u.ID"
          >
            {{ u.DisplayName }}
          </option>
        </select>

        <div class="flex-1" />

        <button
          class="px-4 py-2 rounded-xl bg-purple-600 text-white text-sm font-medium hover:bg-purple-700 shadow-md flex items-center gap-1"
          @click="openCreate"
        >
          ➕ 新建待办
        </button>
      </div>
    </div>

    <!-- 列表 -->
    <div class="bg-white rounded-2xl shadow-sm border border-gray-100 p-4">
      <!-- 骨架屏 -->
      <div
        v-if="store.loading"
        class="space-y-2"
      >
        <TodoItemSkeleton
          v-for="i in 4"
          :key="i"
        />
      </div>
      <!-- 空状态 -->
      <div
        v-else-if="store.todos.length === 0"
        class="text-center py-12 text-gray-400"
      >
        <div class="text-4xl mb-2">
          📭
        </div>
        <div>没有符合条件的待办</div>
      </div>
      <!-- 列表 -->
      <TransitionGroup
        v-else
        tag="div"
        class="space-y-2"
        enter-active-class="transition duration-200 ease-out"
        enter-from-class="opacity-0 translate-y-2"
        enter-to-class="opacity-100 translate-y-0"
        leave-active-class="transition duration-150 ease-in absolute"
        leave-from-class="opacity-100"
        leave-to-class="opacity-0 -translate-x-4"
        move-class="transition duration-200"
      >
        <TodoItem
          v-for="todo in sortedTodos"
          :key="todo.ID"
          :todo="todo"
          :current-user-id="currentUserId"
          :family-users="familyUsers"
          @view="goDetail"
          @edit="goEdit(todo)"
          @toggle="handleToggle"
          @delete="handleDelete"
          @abandon="handleAbandon"
          @unabandon="handleUnabandon"
        />
      </TransitionGroup>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, computed, watch, onMounted } from 'vue'
import { useAuthStore } from '@/stores/auth'
import { useTodoStore } from '@/stores/todo'
import { useRewardStore } from '@/stores/reward'
import { useRouter } from 'vue-router'
import { listUsers, type User } from '@/api/auth'
import TodoItem from '@/views/todo/components/TodoItem.vue'
import TodoItemSkeleton from '@/views/todo/components/TodoItemSkeleton.vue'
import { toast } from '@/composables/useToast'
import { abandonTodo, unabandonTodo, type Todo } from '@/api/todo'
import { sortTodos } from '@/utils/todoSort'

const auth = useAuthStore()
const store = useTodoStore()
const rewardStore = useRewardStore()

const familyUsers = ref<User[]>([])
const showModal = ref(false)
const editingTodo = ref<Todo | null>(null)
const router = useRouter()

const currentUserId = computed(() => auth.user?.ID || 0)

const statusOptions = [
  { value: 'all', label: '全部' },
  { value: 'pending', label: '未完成' },
  { value: 'completed', label: '已完成' },
  { value: 'abandoned', label: '已放弃' },
] as const

const filter = reactive({
  status: 'all' as 'all' | 'pending' | 'completed' | 'abandoned',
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

const sortedTodos = computed(() => sortTodos(store.todos))

function openCreate() {
  editingTodo.value = null
  showModal.value = true
}

function goDetail(todo: Todo) {
  router.push(`/todos/${todo.ID}`)
}

function goEdit(todo: Todo) {
  router.push(`/todos/${todo.ID}/edit`)
}

async function handleToggle(todo: Todo) {
  try {
    // 记录切换前的状态
    const wasCompleted = todo.Completed

    await store.toggleComplete(todo)

    if (!wasCompleted) {
      // 刚完成：显示积分 + 碎片
      const points = todo.PointsPerCompletion ?? 1
      const fragmentDesc = rewardStore.describeFragmentsForTemplate(todo.TemplateID)
      toast.success(
        fragmentDesc ? `已完成 +${points} 积分 ${fragmentDesc}` : `已完成 +${points} 积分`,
      )
      // 刷新奖励池
      if (auth.user?.ID) {
        await Promise.all([
          rewardStore.loadBalance(auth.user.ID),
          rewardStore.loadFragmentBalances(auth.user.ID),
        ])
      }
    } else {
      toast.success('已取消完成')
    }

    await loadList()
  } catch (error: any) {
    toast.error('操作失败：' + (error.message || '未知错误'))
  }
}

async function handleDelete(todo: Todo) {
  let msg = `确定删除「${todo.Title}」吗？`
  if (todo.TemplateID > 0 && !todo.Completed) {
    msg = `这是重复任务的最后一次。\n删除后将不再自动生成新的任务。\n\n确定删除「${todo.Title}」吗？`
  }
  if (!confirm(msg)) return
  try {
    await store.removeTodo(todo.ID)
    toast.success('已删除')
    await loadList()
  } catch (error: any) {
    toast.error('删除失败：' + (error.message || '未知错误'))
  }
}

async function handleAbandon(todo: Todo) {
  if (!confirm(`确定放弃「${todo.Title}」吗？\n放弃后不再出现在待办列表中。`)) return
  try {
    await abandonTodo(todo.ID)
    toast.success('已放弃')
    await loadList()
  } catch (error: any) {
    toast.error('操作失败：' + (error.message || '未知错误'))
  }
}

async function handleUnabandon(todo: Todo) {
  try {
    await unabandonTodo(todo.ID)
    toast.success('已恢复')
    await loadList()
  } catch (error: any) {
    toast.error('操作失败：' + (error.message || '未知错误'))
  }
}

onMounted(async () => {
  await Promise.all([
    loadList(),
    store.loadCategories(),
    store.loadTags(),
    listUsers()
      .then((u) => {
        familyUsers.value = u
      })
      .catch(() => {}),
  ])
})
</script>
