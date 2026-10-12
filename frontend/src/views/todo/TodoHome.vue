<template>
  <div class="w-full space-y-4">
    <!-- 面包屑 + 工具入口 -->
    <div class="flex items-center justify-between flex-wrap gap-3">
      <div class="flex items-center gap-2 text-sm text-gray-500">
        <router-link to="/" class="hover:text-purple-600">🏠 首页</router-link>
        <span>/</span>
        <span class="text-gray-700 font-medium">📝 待办事项</span>
      </div>

      <div class="flex items-center gap-1.5">
        <router-link to="/todos/categories"
          class="text-xs px-3 py-1.5 rounded-lg bg-white border border-gray-200 text-gray-600 hover:border-purple-300 hover:text-purple-600 transition flex items-center gap-1">
          📚 分类
        </router-link>
        <router-link to="/todos/tags"
          class="text-xs px-3 py-1.5 rounded-lg bg-white border border-gray-200 text-gray-600 hover:border-purple-300 hover:text-purple-600 transition flex items-center gap-1">
          🏷️ 标签
        </router-link>
        <router-link v-if="auth.hasPermission('reward:manage')" to="/settings/rewards"
          class="text-xs px-3 py-1.5 rounded-lg bg-white border border-gray-200 text-gray-600 hover:border-purple-300 hover:text-purple-600 transition flex items-center gap-1">
          ⚙️ 奖励设置
        </router-link>
      </div>
    </div>

    <!-- 快速添加 + 详细添加 -->
    <div class="bg-white rounded-2xl shadow-sm border border-gray-100 p-4">
      <div class="flex items-center gap-2">
        <input v-model="quickTitle" type="text" placeholder="快速添加到收集箱..." @keyup.enter="handleQuickAdd"
          class="flex-1 rounded-xl border-gray-200 focus:border-purple-400 focus:ring-2 focus:ring-purple-200 p-2.5 text-sm" />
        <button @click="router.push('/todos/new')"
          class="px-4 py-2.5 rounded-xl bg-purple-600 text-white text-sm font-medium hover:bg-purple-700 shadow-md flex items-center gap-1 flex-shrink-0">
          ➕ 详细添加
        </button>
      </div>
    </div>

    <!-- 加载中 -->
    <div v-if="store.loading" class="grid grid-cols-1 md:grid-cols-3 gap-4">
      <CardSkeleton v-for="i in 3" :key="i" />
    </div>

    <!-- 三列横向布局 -->
    <div v-else class="grid grid-cols-1 md:grid-cols-3 gap-4 items-start">
      <!-- 今日待办 -->
      <SectionCard title="📌 今日待办" :count="todayTodos.length" accent="orange">
        <!-- 空状态 -->
        <div v-if="todayTodos.length === 0" class="text-center py-8 text-gray-400 text-sm">
          <div class="text-3xl mb-2">🎉</div>
          <div>今天没有待办</div>
        </div>

        <!-- 逾期区 -->
        <div v-if="overdueTodos.length > 0">
          <div class="text-xs text-red-500 font-medium mb-2 flex items-center gap-1">
            ⚠️ 逾期（{{ overdueTodos.length }}）
          </div>
          <TransitionGroup tag="div" class="space-y-2" enter-active-class="transition duration-200 ease-out"
            enter-from-class="opacity-0 translate-y-2" enter-to-class="opacity-100 translate-y-0"
            leave-active-class="transition duration-150 ease-in absolute" leave-from-class="opacity-100"
            leave-to-class="opacity-0 -translate-x-4" move-class="transition duration-200">
            <TodoItem v-for="todo in overdueTodos" :key="todo.ID" :todo="todo" :current-user-id="currentUserId"
              :family-users="familyUsers" @view="goDetail" @edit="goEdit(todo)" @toggle="handleToggle"
              @delete="handleDelete" @postpone="handlePostpone" @abandon="handleAbandon" @unabandon="handleUnabandon" />
          </TransitionGroup>
        </div>

        <!-- 分隔线（两部分都有内容时显示） -->
        <div v-if="overdueTodos.length > 0 && todayOnlyTodos.length > 0"
          class="border-t border-dashed border-gray-200 my-3"></div>

        <!-- 今天区 -->
        <div v-if="todayOnlyTodos.length > 0">
          <div class="text-xs text-orange-500 font-medium mb-2 flex items-center gap-1">
            📌 今天（{{ todayOnlyTodos.length }}）
          </div>
          <TransitionGroup tag="div" class="space-y-2" enter-active-class="transition duration-200 ease-out"
            enter-from-class="opacity-0 translate-y-2" enter-to-class="opacity-100 translate-y-0"
            leave-active-class="transition duration-150 ease-in absolute" leave-from-class="opacity-100"
            leave-to-class="opacity-0 -translate-x-4" move-class="transition duration-200">
            <TodoItem v-for="todo in todayOnlyTodos" :key="todo.ID" :todo="todo" :current-user-id="currentUserId"
              :family-users="familyUsers" @view="goDetail" @edit="goEdit(todo)" @toggle="handleToggle"
              @delete="handleDelete" @abandon="handleAbandon" @unabandon="handleUnabandon" @postpone="handlePostpone" />
          </TransitionGroup>
        </div>

        <!-- 今日已完成 -->
        <div v-if="todayCompleted.length > 0" class="border-t border-dashed border-gray-200 mt-3 pt-3">
          <div class="text-xs text-green-600 font-medium mb-2 flex items-center gap-1">
            ✅ 今日已完成（{{ todayCompleted.length }}）
          </div>
          <div class="space-y-2">
            <div v-for="todo in todayCompleted" :key="todo.ID"
              class="flex items-center gap-2 p-2 rounded-lg bg-green-50/30 border border-green-100/50 cursor-pointer hover:bg-green-50 transition"
              @click="goDetail(todo)">
              <span class="text-sm text-green-500">✓</span>
              <span class="flex-1 text-sm text-gray-500 truncate">
                {{ todo.Title }}
              </span>
              <span class="text-xs text-gray-400 flex-shrink-0">
                {{ formatTime(todo.CompletedAt!) }} 完成
              </span>
            </div>
          </div>
        </div>

        <!-- 今日已放弃 -->
        <div v-if="todayAbandoned.length > 0" class="border-t border-dashed border-gray-200 mt-3 pt-3">
          <div class="text-xs text-gray-500 font-medium mb-2 flex items-center gap-1">
            🚫 今日已放弃（{{ todayAbandoned.length }}）
          </div>
          <div class="space-y-2">
            <div v-for="todo in todayAbandoned" :key="todo.ID"
              class="flex items-center gap-2 p-2 rounded-lg bg-gray-50 border border-gray-100 cursor-pointer hover:bg-gray-100 transition group"
              @click="goDetail(todo)">
              <span class="text-sm text-gray-400">🚫</span>
              <span class="flex-1 text-sm text-gray-400 italic truncate">
                {{ todo.Title }}
              </span>
              <span class="text-xs text-gray-400 flex-shrink-0">
                {{ formatTime(todo.AbandonedAt!) }} 放弃
              </span>
              <button @click.stop="handleUnabandon(todo)"
                class="text-xs text-blue-500 hover:text-blue-600 opacity-0 group-hover:opacity-100 transition"
                title="恢复">
                ↩️
              </button>
            </div>
          </div>
        </div>
      </SectionCard>

      <!-- 最近七天 -->
      <SectionCard title="📅 最近七天" :count="weekTodos.length" accent="purple">
        <div v-if="weekTodos.length === 0" class="text-center py-8 text-gray-400 text-sm">
          <div class="text-3xl mb-2">☀️</div>
          <div>未来七天暂时没有安排</div>
        </div>
        <TransitionGroup v-else tag="div" class="space-y-2" enter-active-class="transition duration-200 ease-out"
          enter-from-class="opacity-0 translate-y-2" enter-to-class="opacity-100 translate-y-0"
          leave-active-class="transition duration-150 ease-in absolute" leave-from-class="opacity-100"
          leave-to-class="opacity-0 -translate-x-4" move-class="transition duration-200">
          <TodoItem v-for="todo in weekTodos" :key="todo.ID" :todo="todo" :current-user-id="currentUserId"
            :family-users="familyUsers" @view="goDetail" @edit="goEdit(todo)" @toggle="handleToggle"
            @delete="handleDelete" @abandon="handleAbandon" @unabandon="handleUnabandon" />
        </TransitionGroup>
      </SectionCard>

      <div class="space-y-4">
        <!-- 奖励池 -->
        <SectionCard title="🏆 奖励池" :show-count="false" accent="purple">
          <div class="space-y-3 py-1">
            <!-- 积分 -->
            <div class="text-center">
              <div class="text-3xl font-bold text-purple-600">{{ rewardStore.balance }}</div>
              <div class="text-xs text-gray-500 mt-1">
                {{ appStore.currentChild?.DisplayName }} 的积分
              </div>
            </div>

            <!-- 碎片 -->
            <div v-if="hasFragments" class="pt-2 border-t border-gray-100 space-y-1.5">
              <div v-for="f in rewardStore.fragmentBalances" :key="f.TypeID"
                class="flex items-center justify-between text-sm">
                <span class="flex items-center gap-1.5">
                  <span>{{ f.Icon || '💎' }}</span>
                  <span class="text-gray-600 text-xs">{{ f.Name }}</span>
                </span>
                <span class="font-semibold" :style="{ color: f.Color || '#7c3aed' }">
                  {{ f.Amount }}
                </span>
              </div>
            </div>

            <!-- 券 -->
            <div v-if="hasCredits" class="pt-2 border-t border-gray-100 space-y-1.5">
              <div v-if="rewardStore.creditCounts.available > 0" class="flex items-center justify-between text-sm">
                <span class="flex items-center gap-1.5 text-gray-600 text-xs">🎫 待使用</span>
                <span class="font-semibold text-orange-500">
                  {{ rewardStore.creditCounts.available }} 张
                </span>
              </div>
              <div v-if="rewardStore.creditCounts.used > 0" class="flex items-center justify-between text-sm">
                <span class="flex items-center gap-1.5 text-gray-600 text-xs">⏳ 待核销</span>
                <span class="font-semibold text-blue-500">
                  {{ rewardStore.creditCounts.used }} 张
                </span>
              </div>
            </div>

            <!-- 查看详情 -->
            <router-link to="/rewards"
              class="block text-center text-xs py-2 rounded-lg bg-purple-50 text-purple-600 hover:bg-purple-100 transition font-medium">
              查看详情 →
            </router-link>
          </div>
        </SectionCard>

        <!-- 收集箱 -->
        <SectionCard title="📥 收集箱" :count="inboxTodos.length" accent="blue">
          <div v-if="inboxTodos.length === 0" class="text-center py-8 text-gray-400 text-sm">
            <div class="text-3xl mb-2">📭</div>
            <div>收集箱是空的</div>
          </div>
          <TransitionGroup v-else tag="div" class="space-y-2" enter-active-class="transition duration-200 ease-out"
            enter-from-class="opacity-0 translate-y-2" enter-to-class="opacity-100 translate-y-0"
            leave-active-class="transition duration-150 ease-in absolute" leave-from-class="opacity-100"
            leave-to-class="opacity-0 -translate-x-4" move-class="transition duration-200">
            <TodoItem v-for="todo in inboxTodos" :key="todo.ID" :todo="todo" :current-user-id="currentUserId"
              :family-users="familyUsers" @view="goDetail" @edit="goEdit(todo)" @toggle="handleToggle"
              @delete="handleDelete" @abandon="handleAbandon" @unabandon="handleUnabandon" />
          </TransitionGroup>
        </SectionCard>
      </div>
    </div>

    <!-- 底部入口 -->
    <div class="text-center pt-2">
      <router-link to="/todos/all" class="inline-flex items-center gap-1 text-sm text-purple-600 hover:underline">
        📋 查看全部待办 →
      </router-link>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted, watch } from 'vue'
import { useRouter } from 'vue-router'
import { useAuthStore } from '@/stores/auth'
import { useTodoStore } from '@/stores/todo'
import { listUsers, type User } from '@/api/auth'
import { toast } from '@/composables/useToast'
import TodoItem from '@/components/TodoItem.vue'
import SectionCard from '@/components/SectionCard.vue'
import CardSkeleton from '@/components/CardSkeleton.vue'
import { abandonTodo, unabandonTodo, type Todo } from '@/api/todo'
import { useRewardStore } from '@/stores/reward'
import { useAppStore } from '@/stores/app'

function formatTime(s: string): string {
  const d = new Date(s)
  return d.toLocaleTimeString('zh-CN', { hour: '2-digit', minute: '2-digit' })
}

const auth = useAuthStore()
const store = useTodoStore()
const router = useRouter()
const rewardStore = useRewardStore()
const appStore = useAppStore()

const familyUsers = ref<User[]>([])
const quickTitle = ref('')

const currentUserId = computed(() => auth.user?.ID || 0)
const pendingTodos = computed(() =>
  store.todos.filter(t => !t.Completed && !t.Abandoned)
)

const hasFragments = computed(() =>
  rewardStore.fragmentBalances.some(f => f.Amount > 0)
)

const hasCredits = computed(() =>
  rewardStore.creditCounts.available > 0 ||
  rewardStore.creditCounts.used > 0
)

// 监听当前孩子变化时加载奖励池
watch(() => appStore.currentChild, async (child) => {
  if (child) {
    await rewardStore.loadRewardOverview(child.ID).catch(() => { })
  }
}, { immediate: true })

// 逾期待办（DueDate < 今天，未完成）
const overdueTodos = computed(() => {
  const today = new Date()
  today.setHours(0, 0, 0, 0)

  return pendingTodos.value
    .filter(t => {
      if (!t.DueDate) return false
      return new Date(t.DueDate) < today
    })
    .sort((a, b) => {
      const aDue = new Date(a.DueDate!).getTime()
      const bDue = new Date(b.DueDate!).getTime()
      if (aDue !== bDue) return aDue - bDue  // 逾期最久的在前
      return b.Priority - a.Priority
    })
})

// 今天到期的待办
const todayOnlyTodos = computed(() => {
  const today = new Date()
  today.setHours(0, 0, 0, 0)
  const tomorrow = new Date(today)
  tomorrow.setDate(tomorrow.getDate() + 1)

  return pendingTodos.value
    .filter(t => {
      if (!t.DueDate) return false
      const due = new Date(t.DueDate)
      return due >= today && due < tomorrow
    })
    .sort((a, b) => b.Priority - a.Priority)
})

// 今日待办总数（含逾期）
const todayTodos = computed(() => [...overdueTodos.value, ...todayOnlyTodos.value])

// 今日已完成
const todayCompleted = computed(() => {
  const today = new Date()
  today.setHours(0, 0, 0, 0)
  const tomorrow = new Date(today)
  tomorrow.setDate(tomorrow.getDate() + 1)

  return store.todos
    .filter(t => {
      if (!t.Completed || !t.CompletedAt) return false
      const d = new Date(t.CompletedAt)
      return d >= today && d < tomorrow
    })
    .sort((a, b) =>
      new Date(b.CompletedAt!).getTime() - new Date(a.CompletedAt!).getTime()
    )
})

// 今日已放弃
const todayAbandoned = computed(() => {
  const today = new Date()
  today.setHours(0, 0, 0, 0)
  const tomorrow = new Date(today)
  tomorrow.setDate(tomorrow.getDate() + 1)

  return store.todos
    .filter(t => {
      if (!t.Abandoned || !t.AbandonedAt) return false
      const d = new Date(t.AbandonedAt)
      return d >= today && d < tomorrow
    })
    .sort((a, b) =>
      new Date(b.AbandonedAt!).getTime() - new Date(a.AbandonedAt!).getTime()
    )
})

// 最近七天：今天 <= DueDate < 今天+8天（含今天）
const weekTodos = computed(() => {
  const today = new Date()
  today.setHours(0, 0, 0, 0)
  const dayAfter7 = new Date(today)
  dayAfter7.setDate(dayAfter7.getDate() + 8)

  return pendingTodos.value
    .filter(t => {
      if (!t.DueDate) return false
      const due = new Date(t.DueDate)
      return due >= today && due < dayAfter7
    })
    .sort((a, b) => {
      const aDue = new Date(a.DueDate!).getTime()
      const bDue = new Date(b.DueDate!).getTime()
      if (aDue !== bDue) return aDue - bDue
      return b.Priority - a.Priority
    })
})

// 收集箱：无 DueDate
const inboxTodos = computed(() => {
  return pendingTodos.value
    .filter(t => !t.DueDate)
    .sort((a, b) => {
      if (a.Priority !== b.Priority) return b.Priority - a.Priority
      return new Date(b.CreatedAt).getTime() - new Date(a.CreatedAt).getTime()
    })
})

function goDetail(todo: Todo) {
  router.push(`/todos/${todo.ID}`)
}

function goEdit(todo: Todo) {
  router.push(`/todos/${todo.ID}/edit`)
}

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
        fragmentDesc
          ? `已完成 +${points} 积分 ${fragmentDesc}`
          : `已完成 +${points} 积分`
      )
      // 刷新奖励池
      if (appStore.currentChild) {
        await Promise.all([
          rewardStore.loadBalance(appStore.currentChild.ID),
          rewardStore.loadFragmentBalances(appStore.currentChild.ID),
        ])
      }
    } else {
      toast.success('已取消完成')
    }

    await loadAll()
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
      Priority: 2,
      AssigneeID: currentUserId.value,
    })
    quickTitle.value = ''
    toast.success('已添加到收集箱')
    await loadAll()
  } catch (error: any) {
    toast.error('添加失败：' + (error.message || '未知错误'))
  }
}

async function handlePostpone(todo: Todo) {
  try {
    // 顺延到今天（本地时区中午 12 点，避免跨时区时日期偏移）
    const today = new Date()
    today.setHours(12, 0, 0, 0)
    await store.updateTodo(todo.ID, {
      DueDate: today.toISOString(),
    })
    toast.success('已顺延到今天')
    await loadAll()
  } catch (error: any) {
    toast.error('操作失败：' + (error.message || '未知错误'))
  }
}

async function handleAbandon(todo: Todo) {
  if (!confirm(`确定放弃「${todo.Title}」吗？\n放弃后不再出现在待办列表中。`)) return
  try {
    await abandonTodo(todo.ID)
    toast.success('已放弃')
    await loadAll()
  } catch (error: any) {
    toast.error('操作失败：' + (error.message || '未知错误'))
  }
}

async function handleUnabandon(todo: Todo) {
  try {
    await unabandonTodo(todo.ID)
    toast.success('已恢复')
    await loadAll()
  } catch (error: any) {
    toast.error('操作失败：' + (error.message || '未知错误'))
  }
}

onMounted(async () => {
  await Promise.all([loadAll(), loadFamilyUsers()])
})
</script>