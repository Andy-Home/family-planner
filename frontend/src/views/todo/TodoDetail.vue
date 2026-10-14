<template>
  <div class="w-full max-w-3xl mx-auto space-y-4">
    <!-- 面包屑 -->
    <div class="flex items-center gap-2 text-sm text-gray-500">
      <router-link to="/" class="hover:text-purple-600">🏠 首页</router-link>
      <span>/</span>
      <router-link to="/todos" class="hover:text-purple-600">📝 待办事项</router-link>
      <span>/</span>
      <span class="text-gray-700 font-medium">详情</span>
    </div>

    <!-- 加载中 -->
    <div v-if="loading" class="bg-white rounded-2xl shadow-sm border border-gray-100 p-6">
      <div class="animate-pulse space-y-3">
        <div class="h-7 bg-gray-200 rounded w-2/3"></div>
        <div class="h-3 bg-gray-100 rounded w-full"></div>
        <div class="h-3 bg-gray-100 rounded w-5/6"></div>
      </div>
    </div>

    <!-- 内容 -->
    <template v-else-if="todo">
      <!-- 主卡片 -->
      <div class="bg-white rounded-2xl shadow-sm border border-gray-100 p-6 space-y-5">
        <!-- 状态标记 -->
        <div class="flex items-center gap-2 flex-wrap">
          <span v-if="todo.Abandoned" class="text-xs font-medium text-gray-600 bg-gray-100 px-2 py-0.5 rounded">
            {{ isCourseTask ? '未上课' : '🚫 已放弃' }}
          </span>
          <span v-else-if="todo.Completed" class="text-xs font-medium text-green-600 bg-green-50 px-2 py-0.5 rounded">
            ✅ 已完成
          </span>
          <span v-else-if="isOverdue" class="text-xs font-medium text-red-600 bg-red-50 px-2 py-0.5 rounded">
            ⚠️ 逾期 {{ overdueDays }} 天
          </span>
          <span class="text-xs font-medium px-2 py-0.5 rounded" :class="[priority.bgClass, priority.textClass]">
            {{ priority.name }}
          </span>
        </div>

        <!-- 标题 -->
        <h1 :class="[
          'text-lg font-bold leading-relaxed',
          todo.Abandoned || todo.Completed ? 'text-gray-400' : 'text-gray-900',
        ]">
          {{ todo.Title }}
        </h1>

        <!-- 奖励预览 -->
        <div v-if="!todo.Completed && !todo.Abandoned"
          class="flex items-center gap-2 text-sm text-purple-600 bg-purple-50 px-3 py-2 rounded-lg">
          <span>🎁</span>
          <span>完成后可得</span>
          <span class="font-semibold">+{{ todo.PointsPerCompletion }} 积分</span>
          <span v-if="fragmentRewardDesc" class="text-purple-500">·</span>
          <span v-if="fragmentRewardDesc">{{ fragmentRewardDesc }}</span>
        </div>

        <!-- 描述 -->
        <div v-if="todo.Description" class="text-base text-gray-700 whitespace-pre-wrap leading-relaxed">
          {{ todo.Description }}
        </div>

        <!-- 附件 -->
        <AttachmentPanel v-if="todo.HasAttachment" :todo-id="todo.ID" :readonly="true" />

        <!-- 属性信息 -->
        <div class="pt-4 border-t border-gray-100 grid grid-cols-1 sm:grid-cols-2 gap-3 text-sm">
          <div v-if="todo.Category" class="flex items-center gap-2">
            <span class="text-gray-400 w-16 flex-shrink-0">分类</span>
            <span class="inline-flex items-center gap-1 px-2 py-0.5 rounded-full text-xs" :style="{
              backgroundColor: (todo.Category.Color || '#7c3aed') + '15',
              color: todo.Category.Color || '#7c3aed',
            }">
              <span v-if="todo.Category.Icon">{{ todo.Category.Icon }}</span>
              {{ todo.Category.Name }}
            </span>
          </div>

          <div v-if="todo.DueDate" class="flex items-center gap-2">
            <span class="text-gray-400 w-16 flex-shrink-0">截止</span>
            <span :class="isOverdue ? 'text-red-600 font-medium' : 'text-gray-700'">
              {{ formatFullDate(todo.DueDate) }}
            </span>
          </div>

          <div v-if="todo.Tags && todo.Tags.length > 0" class="flex items-start gap-2">
            <span class="text-gray-400 w-16 flex-shrink-0">标签</span>
            <div class="flex flex-wrap gap-1.5">
              <span v-for="tag in todo.Tags" :key="tag.ID" class="text-xs px-2 py-0.5 rounded-full" :style="{
                backgroundColor: (tag.Color || '#636e72') + '15',
                color: tag.Color || '#636e72',
              }">
                #{{ tag.Name }}
              </span>
            </div>
          </div>

          <div class="flex items-center gap-2">
            <span class="text-gray-400 w-16 flex-shrink-0">分配给</span>
            <span class="text-gray-700">{{ assigneeName }}</span>
          </div>

          <div v-if="todo.Template" class="flex items-center gap-2 sm:col-span-2">
            <span class="text-gray-400 w-16 flex-shrink-0">重复</span>
            <span class="text-gray-700">🔁 {{ repeatLabel }}</span>
          </div>
        </div>

        <!-- 元数据 -->
        <div class="pt-4 border-t border-gray-100 text-xs text-gray-400 space-y-1">
          <div>创建于：{{ formatDateTime(todo.CreatedAt) }}</div>
          <div v-if="todo.CompletedAt">完成于：{{ formatDateTime(todo.CompletedAt) }}</div>
          <div v-if="todo.AbandonedAt">放弃于：{{ formatDateTime(todo.AbandonedAt) }}</div>
          <div class="flex items-center gap-2">
            <span class="text-gray-400 w-16 flex-shrink-0">完成积分</span>
            <span class="text-purple-600 font-medium">+{{ todo.PointsPerCompletion }} 分</span>
          </div>
        </div>
      </div>

      <!-- 操作按钮 -->
      <div class="flex flex-wrap items-center justify-end gap-2">
        <!-- 逾期顺延 -->
        <button v-if="isOverdue && !todo.Completed && !todo.Abandoned" @click="handlePostpone"
          class="px-4 py-2 rounded-xl text-sm font-medium text-orange-600 bg-orange-50 hover:bg-orange-100 transition">
          📅 顺延到今天
        </button>

        <!-- 完成 / 取消完成 -->
        <button v-if="!todo.Abandoned" @click="handleToggleComplete" :class="[
          'px-4 py-2 rounded-xl text-sm font-medium transition',
          todo.Completed
            ? 'bg-gray-100 text-gray-600 hover:bg-gray-200'
            : 'bg-green-500 text-white hover:bg-green-600 shadow-md',
        ]">
          {{ completeLabel }}
        </button>

        <!-- 放弃 / 恢复 -->
        <button v-if="!todo.Completed" @click="handleToggleAbandon" :class="[
          'px-4 py-2 rounded-xl text-sm font-medium transition',
          todo.Abandoned
            ? 'bg-blue-50 text-blue-600 hover:bg-blue-100'
            : 'bg-orange-50 text-orange-600 hover:bg-orange-100',
        ]">
          {{ abandonLabel }}
        </button>

        <!-- 编辑 -->
        <button v-if="canEdit" @click="goEdit"
          class="px-4 py-2 rounded-xl text-sm font-medium bg-purple-600 text-white hover:bg-purple-700 shadow-md">
          ✏️ 编辑
        </button>

        <!-- 删除 -->
        <button v-if="canDelete" @click="handleDelete"
          class="px-4 py-2 rounded-xl text-sm font-medium text-red-600 bg-red-50 hover:bg-red-100 transition">
          🗑️ 删除
        </button>
      </div>
    </template>

    <!-- 未找到 -->
    <div v-else class="text-center py-12 text-gray-400">待办不存在</div>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useAuthStore } from '@/stores/auth'
import { useRewardStore } from '@/stores/reward'
import { listUsers, type User } from '@/api/auth'
import {
  getTodo,
  deleteTodo,
  completeTodo,
  uncompleteTodo,
  abandonTodo,
  unabandonTodo,
  updateTodo,
  type Todo,
} from '@/api/todo'
import { toast } from '@/composables/useToast'
import { getPriorityInfo } from '@/utils/priority'
import { getRepeatLabel } from '@/utils/repeat'
import AttachmentPanel from '@/components/AttachmentPanel.vue'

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
  if (!todo.value?.DueDate || todo.value.Completed) return 0
  const due = new Date(todo.value.DueDate)
  due.setHours(0, 0, 0, 0)
  const today = new Date()
  today.setHours(0, 0, 0, 0)
  const diff = Math.round((today.getTime() - due.getTime()) / (1000 * 60 * 60 * 24))
  return diff > 0 ? diff : 0
})

const isOverdue = computed(() => overdueDays.value > 0)

const assigneeName = computed(() => {
  const u = familyUsers.value.find(u => u.ID === todo.value?.AssigneeID)
  if (!u) return '未知'
  return u.ID === currentUserId.value ? `${u.DisplayName}（我）` : u.DisplayName
})

const repeatLabel = computed(() => {
  if (!todo.value?.Template) return ''
  return getRepeatLabel(todo.value.Template)
})

const fragmentRewardDesc = computed(() => {
  if (!todo.value?.TemplateID) return ''
  const rules = rewardStore.fragmentRules.filter(r => r.TodoTemplateID === todo.value!.TemplateID)
  if (rules.length === 0) return ''
  return rules.map(r => {
    const type = rewardStore.fragmentTypes.find(t => t.ID === r.FragmentTypeID)
    return `+${r.AmountPerCompletion} ${type?.Icon || '💎'}${type?.Name || '碎片'}`
  }).join(' ')
})

const canEdit = computed(() => auth.hasPermission('todo:write'))
const canDelete = computed(() => auth.hasPermission('todo:delete'))

const isCourseTask = computed(() => todo.value?.IsCourseTask || false)

const completeLabel = computed(() => {
  if (!todo.value) return '完成'
  if (todo.value.Completed) {
    return isCourseTask.value ? '↩️ 撤销已上课' : '↩️ 取消完成'
  }
  return isCourseTask.value ? '✓ 标记已上课' : '✓ 标记完成'
})

const abandonLabel = computed(() => {
  if (!todo.value) return '放弃'
  if (todo.value.Abandoned) {
    return isCourseTask.value ? '↩️ 撤销未上课' : '↩️ 恢复'
  }
  return isCourseTask.value ? '🚫 未上课' : '🚫 放弃'
})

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

function goEdit() {
  router.push(`/todos/${todo.value!.ID}/edit`)
}

async function handleToggleComplete() {
  if (!todo.value) return
  try {
    const wasCompleted = todo.value.Completed

    if (wasCompleted) {
      await uncompleteTodo(todo.value.ID)
      toast.success('已取消完成')
    } else {
      await completeTodo(todo.value.ID)

      // 刚完成：显示积分 + 碎片
      const points = todo.value.PointsPerCompletion ?? 1
      const fragmentDesc = rewardStore.describeFragmentsForTemplate(todo.value.TemplateID)
      toast.success(
        fragmentDesc
          ? `已完成 +${points} 积分 ${fragmentDesc}`
          : `已完成 +${points} 积分`
      )

      // 刷新奖励池
      await Promise.all([
        rewardStore.loadBalance(todo.value.AssigneeID),
        rewardStore.loadFragmentBalances(todo.value.AssigneeID),
      ])
    }

    await loadTodo()
  } catch (error: any) {
    toast.error('操作失败：' + (error.message || '未知错误'))
  }
}

async function handleToggleAbandon() {
  if (!todo.value) return

  if (todo.value.Abandoned) {
    // 恢复
    try {
      await unabandonTodo(todo.value.ID)
      toast.success(isCourseTask.value ? '已撤销未上课' : '已恢复')
      await loadTodo()
    } catch (error: any) {
      toast.error('操作失败：' + (error.message || '未知错误'))
    }
    return
  }

  // 放弃
  const confirmMsg = isCourseTask.value
    ? '确定标记为「未上课」吗？\n这不会消耗课时。'
    : '确定放弃此待办吗？放弃后仍可恢复。'
  if (!confirm(confirmMsg)) return

  try {
    await abandonTodo(todo.value.ID)
    toast.success(isCourseTask.value ? '已标记未上课' : '已放弃')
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

function formatFullDate(s: string): string {
  const d = new Date(s)
  return d.toLocaleDateString('zh-CN', { year: 'numeric', month: 'long', day: 'numeric', weekday: 'short' })
}

function formatDateTime(s: string): string {
  const d = new Date(s)
  return d.toLocaleString('zh-CN', { year: 'numeric', month: '2-digit', day: '2-digit', hour: '2-digit', minute: '2-digit' })
}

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