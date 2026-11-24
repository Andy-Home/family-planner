<template>
  <div class="w-full space-y-4 pb-20">
    <!-- 面包屑 + 工具入口 -->
    <div class="flex items-center justify-between flex-wrap gap-3">
      <div class="flex items-center gap-2 text-sm text-gray-500">
        <router-link to="/" class="hover:text-purple-600"> 🏠 首页 </router-link>
        <span>/</span>
        <span class="text-gray-700 font-medium">📝 待办事项</span>
      </div>

      <div class="flex items-center gap-1.5">
        <button
          v-if="hasOverdue"
          :class="[
            'text-xs px-3 py-1.5 rounded-lg border transition',
            bulkMode
              ? 'bg-purple-600 text-white border-purple-600 shadow-sm'
              : 'bg-white border-gray-200 text-gray-600 hover:border-purple-300 hover:text-purple-600',
          ]"
          @click="toggleBulkMode"
        >
          {{ bulkMode ? '✕ 取消批量' : '☑️ 批量顺延' }}
        </button>
        <router-link
          v-if="auth.user?.Role !== 'child'"
          to="/todos/categories"
          class="text-xs px-3 py-1.5 rounded-lg bg-white border border-gray-200 text-gray-600 hover:border-purple-300 hover:text-purple-600 transition"
        >
          📚 分类
        </router-link>
        <router-link
          v-if="auth.user?.Role !== 'child'"
          to="/todos/tags"
          class="text-xs px-3 py-1.5 rounded-lg bg-white border border-gray-200 text-gray-600 hover:border-purple-300 hover:text-purple-600 transition"
        >
          🏷️ 标签
        </router-link>
        <router-link
          v-if="auth.hasPermission('reward:manage') && auth.user?.Role !== 'child'"
          to="/settings/rewards"
          class="text-xs px-3 py-1.5 rounded-lg bg-white border border-gray-200 text-gray-600 hover:border-purple-300 hover:text-purple-600 transition flex items-center gap-1"
        >
          ⚙️ 奖励设置
        </router-link>
      </div>
    </div>

    <!-- 快速添加 -->
    <div class="bg-white rounded-2xl shadow-sm border border-gray-100 p-4">
      <div class="flex items-center gap-2">
        <input
          v-model="quickTitle"
          type="text"
          placeholder="快速添加到收集箱..."
          class="flex-1 rounded-xl border-gray-200 focus:border-purple-400 focus:ring-2 focus:ring-purple-200 p-2.5 text-sm"
          @keyup.enter="handleQuickAdd"
        />

        <button
          class="px-4 py-2.5 rounded-xl bg-indigo-50 text-indigo-600 text-sm font-medium hover:bg-indigo-100 transition flex items-center gap-1 flex-shrink-0"
          @click="showBatchModal = true"
        >
          📋 批量导入
        </button>
        <button
          class="px-4 py-2.5 rounded-xl bg-purple-600 text-white text-sm font-medium hover:bg-purple-700 shadow-md flex items-center gap-1 flex-shrink-0"
          @click="router.push('/todos/new')"
        >
          ➕ 详细添加
        </button>
      </div>
    </div>

    <!-- 加载中 -->
    <div v-if="store.loading" class="grid grid-cols-1 md:grid-cols-3 gap-4">
      <CardSkeleton v-for="i in 3" :key="i" />
    </div>

    <!-- 三列 -->
    <div v-else class="grid grid-cols-1 md:grid-cols-3 gap-4 items-start">
      <!-- 今日待办 -->
      <SectionCard title="📌 今日待办" :count="todayBucket.totalCount" accent="orange">
        <!-- 空状态 -->
        <div v-if="todayBucket.totalCount === 0" class="text-center py-8 text-gray-400 text-sm">
          <div class="text-3xl mb-2">🎉</div>
          <div>今天没有待办</div>
        </div>

        <template v-else>
          <!-- 我的逾期 -->
          <div v-if="todayBucket.myOverdue.length > 0">
            <div class="text-xs text-red-500 font-medium mb-2 flex items-center gap-2">
              ⚠️ 逾期（{{ todayBucket.myOverdue.length }}）
              <button
                v-if="bulkMode"
                class="text-[10px] bg-red-100 px-1.5 py-0.5 rounded text-red-600"
                @click="selectAllOverdue"
              >
                全选逾期
              </button>
            </div>
            <div class="space-y-2">
              <TodoItem
                v-for="todo in todayBucket.myOverdue"
                :key="todo.ID"
                :todo="todo"
                :current-user-id="currentUserId"
                :family-users="familyUsers"
                :show-checkbox="bulkMode"
                :is-checked="selectedIds.has(todo.ID)"
                @check="toggleSelect(todo.ID)"
                @view="goDetail"
                @edit="goEdit"
                @toggle="handleToggle"
                @delete="handleDelete"
                @postpone="handlePostpone"
                @abandon="handleAbandon"
              />
            </div>
          </div>

          <!-- 我的今天 -->
          <div
            v-if="todayBucket.myToday.length > 0"
            :class="
              todayBucket.myOverdue.length > 0
                ? 'border-t border-dashed border-gray-200 mt-3 pt-3'
                : ''
            "
          >
            <div class="text-xs text-orange-500 font-medium mb-2">
              📌 今天（{{ todayBucket.myToday.length }}）
            </div>
            <div class="space-y-2">
              <TodoItem
                v-for="todo in todayBucket.myToday"
                :key="todo.ID"
                :todo="todo"
                :current-user-id="currentUserId"
                :family-users="familyUsers"
                :show-checkbox="bulkMode"
                :is-checked="selectedIds.has(todo.ID)"
                @check="toggleSelect(todo.ID)"
                @view="goDetail"
                @edit="goEdit"
                @toggle="handleToggle"
                @delete="handleDelete"
                @postpone="handlePostpone"
                @abandon="handleAbandon"
              />
            </div>
          </div>

          <!-- 分配出去的逾期 -->
          <AssignedOutSection
            v-if="todayBucket.assignedOutOverdueCount > 0"
            title="分配出去的逾期"
            :groups="todayBucket.assignedOutOverdue"
            :total-count="todayBucket.assignedOutOverdueCount"
            :current-user-id="currentUserId"
            :family-users="familyUsers"
            :bulk-mode="bulkMode"
            :selected-ids="selectedIds"
            show-select-all
            @select-all="selectAllAssignedOutOverdue"
            @check="toggleSelect"
            @view="goDetail"
            @edit="goEdit"
            @toggle="handleToggle"
            @delete="handleDelete"
            @postpone="handlePostpone"
            @abandon="handleAbandon"
          />

          <!-- 分配出去的今天 -->
          <AssignedOutSection
            v-if="todayBucket.assignedOutTodayCount > 0"
            title="分配出去的今天"
            :groups="todayBucket.assignedOutToday"
            :total-count="todayBucket.assignedOutTodayCount"
            :current-user-id="currentUserId"
            :family-users="familyUsers"
            :bulk-mode="bulkMode"
            :selected-ids="selectedIds"
            @check="toggleSelect"
            @view="goDetail"
            @edit="goEdit"
            @toggle="handleToggle"
            @delete="handleDelete"
            @postpone="handlePostpone"
            @abandon="handleAbandon"
          />
        </template>
        <!-- 今日已处理（折叠） -->
        <div
          v-if="todayBucket.processedTodayCount > 0"
          class="border-t border-dashed border-gray-200 mt-3 pt-3"
        >
          <button
            class="w-full flex items-center justify-between mb-2 hover:bg-gray-50 rounded-lg px-1 py-1 transition"
            @click="showTodayCompleted = !showTodayCompleted"
          >
            <span class="text-xs text-gray-500 font-medium flex items-center gap-1">
              ✅ 今日已处理（{{ todayBucket.processedTodayCount }}）
            </span>
            <span class="text-xs text-gray-400">{{
              showTodayCompleted ? '▲ 收起' : '▼ 展开'
            }}</span>
          </button>

          <div v-if="showTodayCompleted" class="space-y-1.5">
            <div
              v-for="todo in todayBucket.processedToday"
              :key="todo.ID"
              :class="[
                'flex items-center gap-2 p-2 rounded-lg border transition group',
                getProcessedStyle(todo).bg,
                getProcessedStyle(todo).border,
              ]"
            >
              <!-- 图标 -->
              <span
                :class="['text-sm flex-shrink-0 w-4 text-center', getProcessedStyle(todo).icon]"
              >
                {{ getProcessedIcon(todo) }}
              </span>

              <!-- 主体（点击进详情） -->
              <div class="flex-1 min-w-0 cursor-pointer" @click="goDetail(todo)">
                <div class="flex items-center gap-1.5 flex-wrap">
                  <span
                    :class="[
                      'text-sm truncate',
                      todo.Completed ? 'text-gray-500' : 'text-gray-400 italic',
                    ]"
                  >
                    {{ todo.Title }}
                  </span>
                  <span
                    v-if="todo.IsCourseTask"
                    class="text-[10px] px-1.5 py-0.5 rounded bg-purple-50 text-purple-600 flex-shrink-0"
                  >
                    课程
                  </span>
                </div>
                <div class="text-xs text-gray-400 flex items-center gap-2 mt-0.5">
                  <span v-if="todo.AssigneeID !== currentUserId">
                    👤
                    {{ familyUsers.find((u) => u.ID === todo.AssigneeID)?.DisplayName || '未知' }}
                  </span>
                  <span
                    >{{ formatTime(getProcessedTime(todo)) }} {{ getProcessedLabel(todo) }}</span
                  >
                </div>
              </div>

              <!-- 已放弃的可以恢复 -->
              <button
                v-if="todo.Abandoned"
                class="text-xs text-blue-500 hover:text-blue-700 transition px-1.5 py-0.5 rounded hover:bg-blue-50 flex-shrink-0 opacity-0 group-hover:opacity-100"
                :title="todo.IsCourseTask ? '撤销未上课' : '恢复'"
                @click="handleRestore(todo)"
              >
                ↩️
              </button>
            </div>
          </div>
        </div>
      </SectionCard>

      <!-- 最近七天 -->
      <SectionCard title="📅 最近七天" :count="weekBucket.totalCount" accent="purple">
        <div v-if="weekBucket.totalCount === 0" class="text-center py-8 text-gray-400 text-sm">
          <div class="text-3xl mb-2">☀️</div>
          <div>未来七天暂时没有安排</div>
        </div>

        <template v-else>
          <!-- 我的任务 -->
          <div v-if="weekBucket.mine.length > 0" class="space-y-2">
            <TodoItem
              v-for="todo in weekBucket.mine"
              :key="todo.ID"
              :todo="todo"
              :current-user-id="currentUserId"
              :family-users="familyUsers"
              @view="goDetail"
              @edit="goEdit"
              @toggle="handleToggle"
              @delete="handleDelete"
              @postpone="handlePostpone"
              @abandon="handleAbandon"
            />
          </div>

          <!-- 分配出去的 -->
          <AssignedOutSection
            v-if="weekBucket.assignedOutCount > 0"
            title="分配出去的"
            :groups="weekBucket.assignedOut"
            :total-count="weekBucket.assignedOutCount"
            :current-user-id="currentUserId"
            :family-users="familyUsers"
            @view="goDetail"
            @edit="goEdit"
            @toggle="handleToggle"
            @delete="handleDelete"
            @postpone="handlePostpone"
            @abandon="handleAbandon"
          />
        </template>
      </SectionCard>

      <!-- 奖励池 + 收集箱 -->
      <div class="space-y-4">
        <SectionCard
          v-if="auth.user?.Role === 'child'"
          title="🏆 奖励池"
          :show-count="false"
          accent="purple"
        >
          <div class="space-y-3 py-1">
            <!-- 积分 -->
            <div class="text-center">
              <div class="text-3xl font-bold text-purple-600">
                {{ rewardStore.balance }}
              </div>
              <div class="text-xs text-gray-500 mt-1">我的积分</div>
            </div>

            <!-- 碎片 -->
            <div v-if="hasFragments" class="pt-2 border-t border-gray-100 space-y-1.5">
              <div
                v-for="f in rewardStore.fragmentBalances"
                :key="f.TypeID"
                class="flex items-center justify-between text-sm"
              >
                <span class="flex items-center gap-1.5">
                  <RewardIcon :image-url="f.IconURL" :emoji="f.Icon" size="sm" />
                  <span class="text-gray-600 text-xs">{{ f.Name }}</span>
                </span>
                <span class="font-semibold" :style="{ color: f.Color || '#7c3aed' }">{{
                  f.Amount
                }}</span>
              </div>
            </div>

            <!-- 券 -->
            <div v-if="hasCredits" class="pt-2 border-t border-gray-100 space-y-1.5">
              <div
                v-if="rewardStore.creditCounts.available > 0"
                class="flex items-center justify-between text-sm"
              >
                <span class="text-gray-600 text-xs">🎫 待使用</span>
                <span class="font-semibold text-orange-500"
                  >{{ rewardStore.creditCounts.available }} 张</span
                >
              </div>
              <div
                v-if="rewardStore.creditCounts.used > 0"
                class="flex items-center justify-between text-sm"
              >
                <span class="text-gray-600 text-xs">⏳ 待核销</span>
                <span class="font-semibold text-blue-500"
                  >{{ rewardStore.creditCounts.used }} 张</span
                >
              </div>
            </div>

            <!-- 查看详情 -->
            <router-link
              to="/rewards"
              class="block text-center text-xs py-2 rounded-lg bg-purple-50 text-purple-600 hover:bg-purple-100 transition font-medium"
            >
              查看详情 →
            </router-link>
          </div>
        </SectionCard>

        <SectionCard title="📥 收集箱" :count="inboxBucket.totalCount" accent="blue">
          <div v-if="inboxBucket.totalCount === 0" class="text-center py-8 text-gray-400 text-sm">
            <div class="text-3xl mb-2">📭</div>
            <div>收集箱是空的</div>
          </div>

          <template v-else>
            <div v-if="inboxBucket.mine.length > 0" class="space-y-2">
              <TodoItem
                v-for="todo in inboxBucket.mine"
                :key="todo.ID"
                :todo="todo"
                :current-user-id="currentUserId"
                :family-users="familyUsers"
                @view="goDetail"
                @edit="goEdit"
                @toggle="handleToggle"
                @delete="handleDelete"
                @postpone="handlePostpone"
                @abandon="handleAbandon"
              />
            </div>

            <AssignedOutSection
              v-if="inboxBucket.assignedOutCount > 0"
              title="分配出去的"
              :groups="inboxBucket.assignedOut"
              :total-count="inboxBucket.assignedOutCount"
              :current-user-id="currentUserId"
              :family-users="familyUsers"
              @view="goDetail"
              @edit="goEdit"
              @toggle="handleToggle"
              @delete="handleDelete"
              @postpone="handlePostpone"
              @abandon="handleAbandon"
            />
          </template>
        </SectionCard>
      </div>
    </div>

    <!-- 底部入口 -->
    <div class="text-center pt-2">
      <router-link
        to="/todos/all"
        class="inline-flex items-center gap-1 text-sm text-purple-600 hover:underline"
      >
        📋 查看全部待办 →
      </router-link>
    </div>

    <!-- 批量操作悬浮栏 -->
    <Transition
      enter-active-class="transition transform duration-200 ease-out"
      enter-from-class="translate-y-10 opacity-0"
      enter-to-class="translate-y-0 opacity-100"
      leave-active-class="transition transform duration-150 ease-in"
      leave-from-class="translate-y-0 opacity-100"
      leave-to-class="translate-y-10 opacity-0"
    >
      <div
        v-if="bulkMode"
        class="fixed bottom-6 left-1/2 -translate-x-1/2 bg-gray-900 text-white rounded-full shadow-2xl px-6 py-3 flex items-center gap-6 z-50"
      >
        <div class="text-sm">
          已选 <span class="font-bold text-purple-400">{{ selectedIds.size }}</span> 项
        </div>
        <div class="w-px h-6 bg-gray-700"></div>
        <button
          :disabled="selectedIds.size === 0 || batching"
          class="text-sm font-medium bg-purple-600 hover:bg-purple-500 disabled:opacity-50 disabled:cursor-not-allowed px-4 py-1.5 rounded-full transition flex items-center gap-1"
          @click="handleBatchPostpone"
        >
          {{ batching ? '处理中...' : '📅 顺延到今天' }}
        </button>
      </div>
    </Transition>

    <HomeworkBatchModal v-model="showBatchModal" @success="loadAll" />
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted, onActivated, onDeactivated } from 'vue'
import { useRouter } from 'vue-router'
import { useAuthStore } from '@/stores/auth'
import { useTodoStore } from '@/stores/todo'
import { useRewardStore } from '@/stores/reward'
import { listUsers, type User } from '@/api/auth'
import { toast } from '@/composables/useToast'
import TodoItem from '@/views/todo/components/TodoItem.vue'
import RewardIcon from '@/components/business/RewardIcon.vue'
import AssignedOutSection from '@/views/todo/components/AssignedOutSection.vue'
import SectionCard from '@/views/todo/components/SectionCard.vue'
import CardSkeleton from '@/views/todo/components/CardSkeleton.vue'
import HomeworkBatchModal from '@/views/todo/components/HomeworkBatchModal.vue'
import type { Todo } from '@/api/todo'
import { formatTime } from '@/utils/date'
import { sortByDue, sortByProcessedTime, sortByInbox, getProcessedTime } from '@/utils/todoSort'

const auth = useAuthStore()
const store = useTodoStore()
const rewardStore = useRewardStore()
const router = useRouter()

const familyUsers = ref<User[]>([])
const quickTitle = ref('')
// 今日已完成折叠状态
const showTodayCompleted = ref(false)

// 批量操作相关状态
const bulkMode = ref(false)
const selectedIds = ref<Set<number>>(new Set())
const batching = ref(false)

const showBatchModal = ref(false)

const currentUserId = computed(() => auth.user?.ID || 0)

// 是否有逾期任务（决定是否显示批量按钮）
const hasOverdue = computed(() => {
  const today = new Date()
  today.setHours(0, 0, 0, 0)
  return store.todos.some(
    (t) => !t.Completed && !t.Abandoned && t.DueDate && new Date(t.DueDate) < today,
  )
})

// 切换批量模式
function toggleBulkMode() {
  bulkMode.value = !bulkMode.value
  if (!bulkMode.value) {
    selectedIds.value.clear()
  }
}

// 选择/取消选择
function toggleSelect(id: number) {
  if (selectedIds.value.has(id)) {
    selectedIds.value.delete(id)
  } else {
    selectedIds.value.add(id)
  }
}

// 一键全选逾期
function selectAllOverdue() {
  const today = new Date()
  today.setHours(0, 0, 0, 0)
  store.todos.forEach((t) => {
    if (!t.Completed && !t.Abandoned && t.DueDate && new Date(t.DueDate) < today) {
      selectedIds.value.add(t.ID)
    }
  })
}

// 仅全选「分配出去的逾期」
function selectAllAssignedOutOverdue() {
  todayBucket.value.assignedOutOverdue.forEach((group) => {
    group.todos.forEach((todo) => {
      selectedIds.value.add(todo.ID)
    })
  })
}

// 批量顺延
async function handleBatchPostpone() {
  if (selectedIds.value.size === 0) return
  batching.value = true
  try {
    const today = new Date()
    today.setHours(12, 0, 0, 0)
    const isoStr = today.toISOString()

    // 并发请求
    await Promise.all(
      Array.from(selectedIds.value).map((id) => store.updateTodo(id, { DueDate: isoStr })),
    )
    toast.success(`已批量顺延 ${selectedIds.value.size} 项任务`)
    selectedIds.value.clear()
    bulkMode.value = false
    await loadAll()
  } catch (e: any) {
    toast.error('批量操作失败：' + (e.message || '未知错误'))
  } finally {
    batching.value = false
  }
}

// ============ 基础拆分 ============

const allPending = computed(() => store.todos.filter((t) => !t.Completed && !t.Abandoned))

// 拆分为「我的」「分配出去的」
function splitByAssignee(todos: Todo[]) {
  const mine: Todo[] = []
  const assignedOut: Todo[] = []
  for (const t of todos) {
    if (t.AssigneeID === currentUserId.value) {
      mine.push(t)
    } else if (t.CreatorID === currentUserId.value) {
      assignedOut.push(t)
    }
  }
  return { mine, assignedOut }
}

// 分配出去的按承担人分组
function groupByAssignee(todos: Todo[]) {
  const groups: Record<number, { userId: number; userName: string; todos: Todo[] }> = {}
  for (const t of todos) {
    if (!groups[t.AssigneeID]) {
      const u = familyUsers.value.find((u) => u.ID === t.AssigneeID)
      groups[t.AssigneeID] = {
        userId: t.AssigneeID,
        userName: u?.DisplayName || '未知',
        todos: [],
      }
    }
    groups[t.AssigneeID].todos.push(t)
  }
  // ★ 组内排序
  for (const g of Object.values(groups)) {
    g.todos.sort(sortByDue)
  }
  return Object.values(groups).sort((a, b) => a.userId - b.userId)
}

// 已处理项的类型标签
function getProcessedLabel(t: Todo): string {
  if (t.Completed) return t.IsCourseTask ? '已上课' : '完成'
  if (t.Abandoned) return t.IsCourseTask ? '未上课' : '放弃'
  return ''
}

// 已处理项的图标
function getProcessedIcon(t: Todo): string {
  if (t.Completed) return '✓'
  if (t.Abandoned) return '🚫'
  return '•'
}

// 已处理项的样式
function getProcessedStyle(t: Todo): { bg: string; border: string; icon: string } {
  if (t.Completed) {
    return { bg: 'bg-green-50/30', border: 'border-green-100/50', icon: 'text-green-500' }
  }
  return { bg: 'bg-gray-50', border: 'border-gray-100', icon: 'text-gray-400' }
}

// 恢复操作
async function handleRestore(todo: Todo) {
  try {
    const { unabandonTodo } = await import('@/api/todo')
    await unabandonTodo(todo.ID)
    toast.success('已恢复')
    await loadAll()
  } catch (error: any) {
    toast.error('恢复失败：' + (error.message || '未知错误'))
  }
}

// ============ 三个分区 ============

// 今日待办
const todayBucket = computed(() => {
  const today = new Date()
  today.setHours(0, 0, 0, 0)
  const tomorrow = new Date(today)
  tomorrow.setDate(tomorrow.getDate() + 1)

  // ===== 未完成（原有）=====
  const overdueTodos = allPending.value.filter((t) => {
    if (!t.DueDate) return false
    return new Date(t.DueDate) < today
  })
  const todayOnlyTodos = allPending.value.filter((t) => {
    if (!t.DueDate) return false
    const due = new Date(t.DueDate)
    return due >= today && due < tomorrow
  })

  // ===== 今日已处理（已完成 + 已放弃/未上课）=====
  const processedToday = store.todos
    .filter((t) => {
      if (t.CreatorID !== currentUserId.value && t.AssigneeID !== currentUserId.value) {
        return false
      }
      if (t.Completed && t.CompletedAt) {
        const d = new Date(t.CompletedAt)
        if (d >= today && d < tomorrow) return true
      }
      if (t.Abandoned && t.AbandonedAt) {
        const d = new Date(t.AbandonedAt)
        if (d >= today && d < tomorrow) return true
      }
      return false
    })
    .sort(sortByProcessedTime)

  const overdueSplit = splitByAssignee(overdueTodos)
  const todaySplit = splitByAssignee(todayOnlyTodos)

  return {
    myOverdue: overdueSplit.mine.sort(sortByDue),
    myToday: todaySplit.mine.sort(sortByDue),
    assignedOutOverdue: groupByAssignee(overdueSplit.assignedOut),
    assignedOutToday: groupByAssignee(todaySplit.assignedOut),
    assignedOutOverdueCount: overdueSplit.assignedOut.length,
    assignedOutTodayCount: todaySplit.assignedOut.length,
    processedToday,
    processedTodayCount: processedToday.length,
    totalCount:
      overdueSplit.mine.length +
      todaySplit.mine.length +
      overdueSplit.assignedOut.length +
      todaySplit.assignedOut.length,
  }
})

// 最近七天（不含今天）
const weekBucket = computed(() => {
  const tomorrow = new Date()
  tomorrow.setHours(0, 0, 0, 0)
  tomorrow.setDate(tomorrow.getDate() + 1)
  const dayAfter7 = new Date(tomorrow)
  dayAfter7.setDate(dayAfter7.getDate() + 7)

  const todos = allPending.value.filter((t) => {
    if (!t.DueDate) return false
    const due = new Date(t.DueDate)
    return due >= tomorrow && due < dayAfter7
  })

  const s = splitByAssignee(todos)
  return {
    mine: s.mine.sort(sortByDue),
    assignedOut: groupByAssignee(s.assignedOut),
    assignedOutCount: s.assignedOut.length,
    totalCount: todos.length,
  }
})

// 收集箱
const inboxBucket = computed(() => {
  const todos = allPending.value.filter((t) => !t.DueDate)
  const s = splitByAssignee(todos)
  return {
    mine: s.mine.sort(sortByInbox),
    assignedOut: groupByAssignee(s.assignedOut),
    assignedOutCount: s.assignedOut.length,
    totalCount: todos.length,
  }
})

// ============ 奖励池 ============

const hasFragments = computed(() => rewardStore.fragmentBalances.some((f) => f.Amount > 0))

const hasCredits = computed(
  () => rewardStore.creditCounts.available > 0 || rewardStore.creditCounts.used > 0,
)

// ============ 加载 ============

async function loadAll() {
  await Promise.all([store.loadTodos({ status: 'all' }), store.loadCategories(), store.loadTags()])
}

async function loadFamilyUsers() {
  try {
    familyUsers.value = await listUsers()
  } catch (e) {
    console.error('加载成员失败', e)
  }
}

async function loadMyReward() {
  const uid = auth.user?.ID
  if (!uid) return
  await rewardStore.loadRewardOverview(uid).catch(() => {})
}

// ============ 操作 ============

function goDetail(todo: Todo) {
  router.push(`/todos/${todo.ID}`)
}

function goEdit(todo: Todo) {
  router.push(`/todos/${todo.ID}/edit`)
}
async function handleToggle(todo: Todo) {
  try {
    const wasCompleted = todo.Completed
    const isForMe = todo.AssigneeID === currentUserId.value
    await store.toggleComplete(todo)

    if (!wasCompleted) {
      const points = todo.PointsPerCompletion ?? 1
      const fragmentDesc = rewardStore.describeFragmentsForTemplate(todo.TemplateID)

      if (isForMe) {
        toast.success(
          fragmentDesc ? `已完成 +${points} 积分 ${fragmentDesc}` : `已完成 +${points} 积分`,
        )
        if (auth.user?.ID) {
          await Promise.all([
            rewardStore.loadBalance(auth.user.ID),
            rewardStore.loadFragmentBalances(auth.user.ID),
          ])
        }
      } else {
        const assignee = familyUsers.value.find((u) => u.ID === todo.AssigneeID)
        toast.success(`已完成，${assignee?.DisplayName || '孩子'} +${points} 积分`)
      }
    } else {
      toast.success(todo.IsCourseTask ? '已撤销上课标记' : '已取消完成')
    }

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
    await loadAll()
  } catch (error: any) {
    toast.error('删除失败：' + (error.message || '未知错误'))
  }
}

async function handlePostpone(todo: Todo) {
  try {
    const today = new Date()
    today.setHours(12, 0, 0, 0)
    await store.updateTodo(todo.ID, { DueDate: today.toISOString() })
    toast.success('已顺延到今天')
    await loadAll()
  } catch (error: any) {
    toast.error('操作失败：' + (error.message || '未知错误'))
  }
}

async function handleAbandon(todo: Todo) {
  if (!confirm(`确定放弃「${todo.Title}」吗？`)) return
  try {
    const { abandonTodo } = await import('@/api/todo')
    await abandonTodo(todo.ID)
    toast.success('已放弃')
    await loadAll()
  } catch (error: any) {
    toast.error('操作失败：' + (error.message || '未知错误'))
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

onMounted(async () => {
  await Promise.all([loadAll(), loadFamilyUsers()])
  await loadMyReward()
})

let scrollY = 0
onDeactivated(() => {
  scrollY = window.scrollY
})
onActivated(() => {
  loadAll()
  window.scrollTo(0, scrollY)
})
</script>
