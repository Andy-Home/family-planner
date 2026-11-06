<template>
  <div class="w-full max-w-3xl mx-auto space-y-4">
    <!-- 面包屑 -->
    <div class="flex items-center gap-2 text-sm text-gray-500">
      <router-link to="/" class="hover:text-purple-600 transition"> 🏠 首页 </router-link>
      <span>/</span>
      <router-link to="/todos" class="hover:text-purple-600 transition"> 📝 待办事项 </router-link>
      <span>/</span>
      <span class="text-gray-700 font-medium">详情</span>
    </div>

    <!-- 加载中 -->
    <div v-if="loading" class="bg-white rounded-2xl shadow-sm border border-gray-100 p-8">
      <div class="animate-pulse space-y-4">
        <div class="h-4 bg-gray-200 rounded w-1/4" />
        <div class="h-8 bg-gray-200 rounded w-2/3" />
        <div class="h-24 bg-gray-100 rounded-xl w-full" />
      </div>
    </div>

    <template v-else-if="todo">
      <!-- ============ 主卡片 ============ -->
      <div class="bg-white rounded-2xl shadow-sm border border-gray-100 overflow-hidden">
        <!-- 状态色条 -->
        <div :class="statusBarClass" class="h-1.5" :style="statusBarStyle" />

        <div class="p-6 sm:p-8 space-y-6">
          <!-- ① 状态标签 -->
          <div class="flex items-center gap-2 flex-wrap">
            <span
              v-if="todo.Abandoned"
              class="text-xs font-medium px-2.5 py-1 rounded-md bg-gray-100 text-gray-600"
            >
              {{ todo.IsCourseTask ? '🚫 未上课' : '🚫 已放弃' }}
            </span>
            <span
              v-else-if="todo.Completed"
              class="text-xs font-medium px-2.5 py-1 rounded-md bg-green-50 text-green-600 border border-green-100"
            >
              {{ todo.IsCourseTask ? '✅ 已上课' : '✅ 已完成' }}
            </span>
            <span
              v-else-if="isOverdue"
              class="text-xs font-medium px-2.5 py-1 rounded-md bg-red-50 text-red-600 border border-red-100"
            >
              ⚠️ 逾期 {{ overdueDays }} 天
            </span>

            <span
              class="text-xs font-medium px-2.5 py-1 rounded-md"
              :class="[priority.bgClass, priority.textClass]"
            >
              {{ priority.name }}
            </span>

            <span
              v-if="todo.IsCourseTask"
              class="text-xs font-medium px-2.5 py-1 rounded-md bg-purple-50 text-purple-600 border border-purple-100"
            >
              🎓 课程待办
            </span>
          </div>

          <!-- ② 标题 -->
          <h1
            :class="[
              'text-2xl sm:text-3xl font-bold leading-snug tracking-tight',
              todo.Abandoned || todo.Completed ? 'text-gray-400' : 'text-gray-900',
            ]"
          >
            {{ todo.Title }}
          </h1>

          <!-- ③ 属性 + 奖励预览 -->
          <div class="flex items-center gap-2 flex-wrap pb-2">
            <!-- 分类 -->
            <span
              v-if="todo.Category"
              class="inline-flex items-center gap-1 px-3 py-1 rounded-full text-xs font-medium"
              :style="{
                backgroundColor: (todo.Category.Color || '#7c3aed') + '15',
                color: todo.Category.Color || '#7c3aed',
              }"
            >
              <span v-if="todo.Category.Icon">{{ todo.Category.Icon }}</span>
              {{ todo.Category.Name }}
            </span>

            <!-- 标签 -->
            <span
              v-for="tag in todo.Tags || []"
              :key="tag.ID"
              class="text-xs px-3 py-1 rounded-full"
              :style="{
                backgroundColor: (tag.Color || '#636e72') + '15',
                color: tag.Color || '#636e72',
              }"
            >
              #{{ tag.Name }}
            </span>

            <!-- 截止日期 -->
            <span
              v-if="todo.DueDate"
              class="inline-flex items-center gap-1 text-xs px-3 py-1 rounded-full"
              :class="
                isOverdue ? 'text-red-600 bg-red-50 font-medium' : 'text-gray-600 bg-gray-100'
              "
            >
              📅 {{ formatRelativeDate(todo.DueDate) }}
              <span v-if="isOverdue" class="ml-0.5">· 逾期{{ overdueDays }}天</span>
            </span>

            <!-- 分配给 -->
            <span
              v-if="auth.user?.Role !== 'child'"
              class="inline-flex items-center gap-1 text-xs px-3 py-1 rounded-full text-gray-600 bg-gray-100"
            >
              👤 {{ assigneeName }}
            </span>

            <!-- 重复规则 -->
            <span
              v-if="todo.Template"
              class="inline-flex items-center gap-1 text-xs px-3 py-1 rounded-full text-gray-600 bg-gray-100"
            >
              🔁 {{ repeatLabel }}
            </span>

            <!-- 奖励预览（未完成时显示，融入属性栏） -->
            <span
              v-if="!todo.Completed && !todo.Abandoned && hasRewardPreview"
              class="inline-flex items-center gap-1 px-3 py-1 rounded-full text-xs font-medium text-purple-700 bg-purple-50 border border-purple-100"
            >
              🎁
              <template v-if="todo.PointsPerCompletion > 0">
                +{{ todo.PointsPerCompletion }} 积分
              </template>
              <template v-if="todo.PointsPerCompletion > 0 && fragmentRewardDesc">
                <span class="text-purple-300 px-0.5">|</span>
              </template>
              <template v-if="fragmentRewardDesc">{{ fragmentRewardDesc }}</template>
            </span>
          </div>

          <!-- ④ 描述 -->
          <div v-if="todo.Description" class="pt-2">
            <div class="text-xs text-gray-400 mb-2 font-medium tracking-wide">描述</div>
            <div
              class="text-sm text-gray-700 whitespace-pre-wrap leading-relaxed bg-gray-50/80 rounded-xl p-4 border border-gray-100"
            >
              {{ todo.Description }}
            </div>
          </div>

          <!-- ⑤ 子任务区域 -->
          <div v-if="todo.Items && todo.Items.length > 0" class="pt-4 border-t border-gray-50">
            <div class="flex items-center justify-between mb-4">
              <h3 class="text-sm font-semibold text-gray-800 flex items-center gap-2">
                <span>📋 子任务清单</span>
                <span
                  class="text-xs font-medium text-gray-500 bg-gray-100 px-2 py-0.5 rounded-full"
                >
                  {{ completedCount }} / {{ todo.Items.length }}
                </span>
              </h3>
              <!-- 进度条 -->
              <div class="flex-1 max-w-[200px] h-1.5 bg-gray-100 rounded-full overflow-hidden ml-4">
                <div
                  class="h-full bg-purple-500 rounded-full transition-all duration-300"
                  :style="{ width: (completedCount / todo.Items.length) * 100 + '%' }"
                />
              </div>
            </div>

            <TodoItemList :items="todo.Items" :editable="true" @toggle="handleToggleItem" />

            <div
              v-if="todo.Completed"
              class="mt-4 text-xs text-center text-green-600 bg-green-50 py-2 rounded-xl border border-green-100"
            >
              ✅ 所有子任务已完成，主待办已自动完成
            </div>
          </div>

          <!-- ⑥ 附件 -->
          <div v-if="todo.HasAttachment" class="pt-4 border-t border-gray-50">
            <AttachmentPanel :todo-id="todo.ID" :readonly="true" />
          </div>

          <!-- ⑦ 元数据 -->
          <div class="pt-4 border-t border-gray-50 text-xs text-gray-400 space-y-1">
            <div>创建于：{{ formatDateTime(todo.CreatedAt) }}</div>
            <div v-if="todo.CompletedAt">完成于：{{ formatDateTime(todo.CompletedAt) }}</div>
            <div v-if="todo.AbandonedAt">放弃于：{{ formatDateTime(todo.AbandonedAt) }}</div>
          </div>
        </div>
      </div>

      <!-- ============ 操作按钮 ============ -->
      <div class="flex flex-wrap items-center justify-end gap-2 sticky bottom-4">
        <!-- 逾期顺延 -->
        <button
          v-if="isOverdue && !todo.Completed && !todo.Abandoned"
          class="px-4 py-2.5 rounded-xl text-sm font-medium text-orange-600 bg-orange-50 hover:bg-orange-100 transition shadow-sm border border-orange-100"
          @click="handlePostpone"
        >
          📅 顺延到今天
        </button>

        <!-- 完成 / 取消完成 -->
        <button
          v-if="!todo.Abandoned"
          :class="[
            'px-6 py-2.5 rounded-xl text-sm font-medium transition shadow-sm',
            todo.Completed
              ? 'bg-white border border-gray-200 text-gray-600 hover:bg-gray-50'
              : 'bg-green-500 text-white hover:bg-green-600',
          ]"
          @click="handleToggleComplete"
        >
          {{ completeLabel }}
        </button>

        <!-- 放弃 / 恢复 -->
        <button
          v-if="!todo.Completed"
          :class="[
            'px-4 py-2.5 rounded-xl text-sm font-medium transition shadow-sm border',
            todo.Abandoned
              ? 'bg-white border-blue-200 text-blue-600 hover:bg-blue-50'
              : 'bg-white border-orange-200 text-orange-600 hover:bg-orange-50',
          ]"
          @click="handleToggleAbandon"
        >
          {{ abandonLabel }}
        </button>

        <!-- 编辑 -->
        <button
          v-if="canEdit"
          class="px-6 py-2.5 rounded-xl text-sm font-medium bg-purple-600 text-white hover:bg-purple-700 shadow-md transition"
          @click="goEdit"
        >
          ✏️ 编辑
        </button>

        <!-- 删除 -->
        <button
          v-if="canDelete"
          class="px-4 py-2.5 rounded-xl text-sm font-medium text-red-600 bg-white border border-red-200 hover:bg-red-50 transition shadow-sm"
          @click="handleDelete"
        >
          🗑️ 删除
        </button>
      </div>
    </template>

    <!-- 未找到 -->
    <div v-else class="text-center py-12 text-gray-400">待办不存在</div>

    <DiffDialog
      v-model="showDiffDialog"
      :diffs="diffData"
      @confirm="handleConfirmWithUpdate"
      @cancel="handleCancelUpdate"
    />
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useAuthStore } from '@/stores/auth'
import { useRewardStore } from '@/stores/reward'
import { listUsers, type User } from '@/api/auth'
import { formatDateTime, formatRelativeDate } from '@/utils/date'
import {
  getTodo,
  deleteTodo,
  completeTodo,
  uncompleteTodo,
  abandonTodo,
  unabandonTodo,
  updateTodo,
  type Todo,
  toggleTodoItem,
  getCompletePreview,
  type TodoItem,
} from '@/api/todo'
import { toast } from '@/composables/useToast'
import { getPriorityInfo } from '@/utils/priority'
import { getRepeatLabel } from '@/utils/repeat'
import AttachmentPanel from '@/views/todo/components/AttachmentPanel.vue'
import TodoItemList from '@/views/todo/components/TodoItemList.vue'
import DiffDialog from '@/views/workout/components/DiffDialog.vue'
import type { PlanItemDiff } from '@/api/todo'

const showDiffDialog = ref(false)
const diffData = ref<PlanItemDiff[]>([])

const route = useRoute()
const router = useRouter()
const auth = useAuthStore()
const rewardStore = useRewardStore()

const loading = ref(false)
const todo = ref<Todo | null>(null)
const familyUsers = ref<User[]>([])

const currentUserId = computed(() => auth.user?.ID || 0)

const priority = computed(() => getPriorityInfo(todo.value?.Priority ?? 1))

const overdueDays = computed(() => {
  if (!todo.value?.DueDate || todo.value.Completed || todo.value.Abandoned) return 0
  const due = new Date(todo.value.DueDate)
  due.setHours(0, 0, 0, 0)
  const today = new Date()
  today.setHours(0, 0, 0, 0)
  const diff = Math.round((today.getTime() - due.getTime()) / (1000 * 60 * 60 * 24))
  return diff > 0 ? diff : 0
})

const isOverdue = computed(() => overdueDays.value > 0)

const assigneeName = computed(() => {
  const u = familyUsers.value.find((u) => u.ID === todo.value?.AssigneeID)
  if (!u) return '未知'
  return u.ID === currentUserId.value ? `${u.DisplayName}（我）` : u.DisplayName
})

const repeatLabel = computed(() => {
  if (!todo.value?.Template) return ''
  return getRepeatLabel(todo.value.Template)
})

const canEdit = computed(() => auth.hasPermission('todo:write'))
const canDelete = computed(() => auth.hasPermission('todo:delete'))

// 状态色条（顶部 1px 细条）
const statusBarClass = computed(() => {
  if (!todo.value) return 'bg-transparent'
  if (todo.value.Abandoned) return 'bg-gray-300'
  if (todo.value.Completed) return 'bg-green-400'
  if (isOverdue.value) return 'bg-red-400'
  return `bg-[${priority.value.color}]` // 未完成用优先级色
})

const statusBarStyle = computed(() => {
  if (!todo.value) return {}
  if (todo.value.Abandoned) return { backgroundColor: '#d1d5db' }
  if (todo.value.Completed) return { backgroundColor: '#4ade80' }
  if (isOverdue.value) return { backgroundColor: '#f87171' }
  return { backgroundColor: priority.value.color }
})

// 奖励预览显示条件
const hasRewardPreview = computed(() => {
  const points = todo.value?.PointsPerCompletion ?? 0
  return points > 0 || fragmentRewardDesc.value !== ''
})

const fragmentRewardDesc = computed(() => {
  if (!todo.value?.TemplateID) return ''
  const rules = rewardStore.fragmentRules.filter((r) => r.TodoTemplateID === todo.value!.TemplateID)
  if (rules.length === 0) return ''
  return rules
    .map((r) => {
      const type = rewardStore.fragmentTypes.find((t) => t.ID === r.FragmentTypeID)
      return `+${r.AmountPerCompletion} ${type?.Icon || '💎'}${type?.Name || '碎片'}`
    })
    .join(' ')
})

// 完成按钮文案
const completeLabel = computed(() => {
  if (!todo.value) return '完成'
  if (todo.value.Completed) {
    return todo.value.IsCourseTask ? '↩️ 撤销已上课' : '↩️ 取消完成'
  }
  return todo.value.IsCourseTask ? '✓ 标记已上课' : '✓ 标记完成'
})

// 放弃按钮文案
const abandonLabel = computed(() => {
  if (!todo.value) return '放弃'
  if (todo.value.Abandoned) {
    return todo.value.IsCourseTask ? '↩️ 撤销未上课' : '↩️ 恢复'
  }
  return todo.value.IsCourseTask ? '🚫 未上课' : '🚫 放弃'
})

// 计算已完成的子任务数
const completedCount = computed(() => {
  if (!todo.value?.Items) return 0
  return todo.value.Items.filter((i: TodoItem) => i.Completed).length
})

// ============ 数据加载 ============

async function loadTodo() {
  const id = Number(route.params.id)
  if (!id) {
    router.replace('/todos')
    return
  }
  loading.value = true
  try {
    todo.value = await getTodo(id)
  } catch (error: any) {
    toast.error('加载失败：' + (error.message || '未知错误'))
    router.replace('/todos')
  } finally {
    loading.value = false
  }
}

async function loadFamilyUsers() {
  try {
    familyUsers.value = await listUsers()
  } catch (e) {
    console.error('加载成员失败', e)
  }
}

// ============ 操作 ============

function goEdit() {
  router.push(`/todos/${todo.value!.ID}/edit`)
}

async function handleToggleComplete() {
  if (!todo.value) return

  // ============ 撤销完成 ============
  if (todo.value.Completed) {
    try {
      await uncompleteTodo(todo.value.ID)
      toast.success(todo.value.IsCourseTask ? '已撤销上课标记' : '已取消完成')
      await loadTodo()
    } catch (error: any) {
      toast.error('操作失败：' + (error.message || '未知错误'))
    }
    return
  }

  // ============ 完成待办 ============
  // 普通待办：直接完成
  if (todo.value.TodoType !== 'workout') {
    try {
      await completeTodo(todo.value.ID, {})
      const points = todo.value.PointsPerCompletion ?? 0
      toast.success(points > 0 ? `已完成 +${points} 积分` : '已完成')
      await loadTodo()
    } catch (error: any) {
      toast.error('操作失败：' + (error.message || '未知错误'))
    }
    return
  }

  // 锻炼待办：先调差异预览
  try {
    const preview = await getCompletePreview(todo.value.ID)
    if (preview.NeedConfirm) {
      diffData.value = preview.Diff
      showDiffDialog.value = true
    } else {
      await completeTodo(todo.value.ID, {})
      toast.success('已完成')
      await loadTodo()
    }
  } catch (error: any) {
    toast.error('操作失败：' + (error.message || '未知错误'))
  }
}

async function handleToggleAbandon() {
  if (!todo.value) return

  if (todo.value.Abandoned) {
    try {
      await unabandonTodo(todo.value.ID)
      toast.success(todo.value.IsCourseTask ? '已撤销未上课' : '已恢复')
      await loadTodo()
    } catch (error: any) {
      toast.error('操作失败：' + (error.message || '未知错误'))
    }
    return
  }

  const confirmMsg = todo.value.IsCourseTask
    ? '确定标记为「未上课」吗？\n这不会消耗课时。'
    : '确定放弃此待办吗？放弃后仍可恢复。'
  if (!confirm(confirmMsg)) return

  try {
    await abandonTodo(todo.value.ID)
    toast.success(todo.value.IsCourseTask ? '已标记未上课' : '已放弃')
    await loadTodo()
  } catch (error: any) {
    toast.error('操作失败：' + (error.message || '未知错误'))
  }
}

async function handlePostpone() {
  if (!todo.value) return
  try {
    const today = new Date()
    today.setHours(12, 0, 0, 0)
    await updateTodo(todo.value.ID, { DueDate: today.toISOString() })
    toast.success('已顺延到今天')
    await loadTodo()
  } catch (error: any) {
    toast.error('操作失败：' + (error.message || '未知错误'))
  }
}

async function handleDelete() {
  if (!todo.value) return
  let msg = `确定删除「${todo.value.Title}」吗？`
  if (todo.value.TemplateID > 0 && !todo.value.Completed) {
    msg = `这是重复任务的最后一次。\n删除后将不再自动生成新的任务。\n\n确定删除「${todo.value.Title}」吗？`
  }
  if (!confirm(msg)) return
  try {
    await deleteTodo(todo.value.ID)
    toast.success('已删除')
    router.push('/todos')
  } catch (error: any) {
    toast.error('删除失败：' + (error.message || '未知错误'))
  }
}

// 处理子任务勾选
async function handleToggleItem(item: TodoItem) {
  if (!todo.value) return
  try {
    const res = await toggleTodoItem(todo.value.ID, item.ID)

    if (res.Completed) {
      // 普通待办勾完最后一项，自动完成
      toast.success('所有子任务已完成，待办已自动完成')
      await loadTodo()
    } else if (res.NeedConfirm) {
      // 锻炼待办勾完最后一项，有差异，弹窗
      diffData.value = res.Diff
      showDiffDialog.value = true
      await loadTodo() // 先刷新子任务状态（当前项已打勾）
    } else {
      // 只是勾选了一个，还没全部完成
      await loadTodo()
    }
  } catch (error: any) {
    toast.error('操作失败：' + (error.message || '未知错误'))
  }
}
// 弹窗选择「仅本次完成」
async function handleCancelUpdate() {
  showDiffDialog.value = false
  if (!todo.value) return
  try {
    await completeTodo(todo.value.ID, {})
    toast.success('已完成（仅本次）')
    await loadTodo()
  } catch (error: any) {
    toast.error(error.message || '操作失败')
  }
}

// 弹窗选择「更新计划并完成」
async function handleConfirmWithUpdate(updateIds: number[]) {
  showDiffDialog.value = false
  if (!todo.value) return
  try {
    await completeTodo(todo.value.ID, { UpdatePlanItemIDs: updateIds })
    toast.success('已更新计划并完成')
    await loadTodo()
  } catch (error: any) {
    toast.error(error.message || '操作失败')
  }
}

// ============ 生命周期 ============

watch(() => route.params.id, loadTodo)

onMounted(async () => {
  await Promise.all([
    loadTodo(),
    loadFamilyUsers(),
    rewardStore.loadFragmentTypes(),
    rewardStore.loadFragmentRules(),
  ])
})
</script>
