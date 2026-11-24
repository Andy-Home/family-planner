<template>
  <div
    :class="[
      'relative overflow-hidden group flex items-start gap-3 p-3 rounded-xl border transition',
      todo.Completed
        ? 'bg-gray-50 border-gray-100 opacity-60'
        : isOverdue
          ? 'bg-red-50/30 border-red-100 hover:border-red-200'
          : 'bg-white border-gray-100 hover:border-purple-200 hover:shadow-sm',
    ]"
  >
    <!-- 进度条 -->
    <div
      v-if="todo.Items && todo.Items.length > 0 && !todo.Completed"
      class="absolute inset-y-0 left-0 bg-purple-500/10 transition-all duration-500 ease-out pointer-events-none"
      :style="{ width: `${itemProgress}%` }"
    ></div>

    <!-- 批量模式复选框 -->
    <div
      v-if="showCheckbox"
      class="relative z-10 flex-shrink-0 flex items-center justify-center w-5 h-5 mt-0.5 mr-1"
    >
      <input
        type="checkbox"
        :checked="isChecked"
        class="w-4 h-4 rounded border-gray-300 text-purple-600 focus:ring-purple-500 cursor-pointer"
        @change="$emit('check', todo.ID)"
        @click.stop
      />
    </div>

    <!-- 复选框 -->
    <button
      :disabled="todo.Abandoned"
      :class="[
        'relative z-10 flex-shrink-0 w-5 h-5 mt-0.5 rounded-md border-2 flex items-center justify-center transition',
        todo.Abandoned
          ? 'bg-gray-100 border-gray-200 cursor-not-allowed'
          : todo.Completed
            ? isCourseTask
              ? 'bg-purple-500 border-purple-500 text-white'
              : 'bg-green-500 border-green-500 text-white'
            : 'border-gray-300 hover:border-purple-400 cursor-pointer',
      ]"
      :title="
        todo.Abandoned
          ? '已标记未上课'
          : isCourseTask
            ? todo.Completed
              ? '已上课'
              : '点击标记已上课'
            : todo.Completed
              ? '已完成'
              : '点击标记完成'
      "
      @click.stop="toggle"
    >
      <span v-if="todo.Completed" class="text-xs">✓</span>
      <span v-else-if="todo.Abandoned" class="text-xs text-gray-400">—</span>
    </button>

    <!-- 优先级色条 -->
    <span
      class="relative z-10 flex-shrink-0 w-1 rounded-full self-stretch mt-0.5 mb-0.5"
      :style="{ backgroundColor: barColor }"
      :title="priority.name"
    />

    <!-- 内容区：主行 + 次行 -->
    <div class="relative z-10 flex-1 min-w-0">
      <!-- ========== 主行：标题 + 时间 + 菜单（始终优先显示） ========== -->
      <div class="flex items-start gap-2">
        <!-- 标题区：独占剩余空间 -->
        <div class="flex-1 min-w-0 cursor-pointer" @click="$emit('view', todo)">
          <div class="flex items-center gap-2 flex-wrap min-w-0">
            <span
              :class="[
                'text-sm font-medium break-words',
                todo.Abandoned
                  ? 'text-gray-400 line-through italic'
                  : todo.Completed
                    ? 'text-gray-400'
                    : 'text-gray-800',
              ]"
            >
              {{ todo.Title }}
            </span>
            <span
              v-if="todo.Abandoned"
              class="flex-shrink-0 text-xs font-medium text-gray-500 bg-gray-200 px-1.5 py-0.5 rounded"
            >
              {{ isCourseTask ? '未上课' : '已放弃' }}
            </span>
            <span
              v-if="isOverdue"
              class="flex-shrink-0 text-xs font-medium text-red-600 bg-red-100 px-1.5 py-0.5 rounded"
            >
              逾期 {{ overdueDays }} 天
            </span>
          </div>
        </div>

        <!-- 右侧固定区：时间 + 菜单（不参与标题挤压） -->
        <div class="flex items-center gap-1.5 flex-shrink-0">
          <span v-if="timeInfo" :class="['text-xs whitespace-nowrap', timeInfo.color]">
            <span v-if="timeInfo.prefix">{{ timeInfo.prefix }} · </span>{{ timeInfo.label }}
          </span>

          <!-- 三点菜单 -->
          <div ref="menuRef" class="relative">
            <button
              ref="menuBtnRef"
              class="text-gray-400 hover:text-gray-600 hover:bg-gray-100 transition w-6 h-6 rounded-md flex items-center justify-center text-base leading-none"
              title="更多操作"
              @click.stop="toggleMenu"
            >
              ⋮
            </button>
          </div>
        </div>
      </div>

      <!-- ========== 次行：元信息（可自由换行，不挤压标题） ========== -->
      <div
        v-if="hasMeta"
        class="mt-1.5 flex items-center gap-2 flex-wrap cursor-pointer"
        @click="$emit('view', todo)"
      >
        <!-- 分配给 -->
        <span v-if="showAssignee" class="text-xs text-gray-400 flex items-center gap-0.5">
          👤 {{ assigneeName }}
        </span>

        <!-- 分类 -->
        <span
          v-if="todo.Category"
          class="inline-flex items-center gap-1 text-xs px-2 py-0.5 rounded-full whitespace-nowrap"
          :style="{
            backgroundColor: (todo.Category.Color || '#7c3aed') + '15',
            color: todo.Category.Color || '#7c3aed',
          }"
        >
          <span v-if="todo.Category.Icon">{{ todo.Category.Icon }}</span>
          {{ todo.Category.Name }}
        </span>

        <!-- 标签 -->
        <template v-if="hasTags">
          <span
            v-for="tag in todo.Tags"
            :key="tag.ID"
            class="text-xs px-2 py-0.5 rounded-full whitespace-nowrap"
            :style="{
              backgroundColor: (tag.Color || '#636e72') + '15',
              color: tag.Color || '#636e72',
            }"
          >
            #{{ tag.Name }}
          </span>
        </template>

        <!-- 顺延按钮 -->
        <button
          v-if="isOverdue && !todo.Abandoned && !todo.Completed"
          class="text-xs text-orange-500 hover:text-orange-600 hover:bg-orange-50 transition px-2 py-1 rounded-md flex items-center gap-0.5 whitespace-nowrap"
          title="顺延到今天"
          @click.stop="$emit('postpone', todo)"
        >
          📅 顺延
        </button>
      </div>

      <!-- 菜单本体：Teleport 到 body -->
      <Teleport to="body">
        <Transition
          enter-active-class="transition duration-150 ease-out"
          enter-from-class="opacity-0"
          enter-to-class="opacity-100"
          leave-active-class="transition duration-100 ease-in"
          leave-from-class="opacity-100"
          leave-to-class="opacity-0"
        >
          <div
            v-if="showMenu"
            ref="menuContentRef"
            class="fixed w-32 bg-white rounded-xl shadow-xl border border-gray-100 py-1 text-sm z-[200]"
            :style="menuStyle"
            @click.stop
          >
            <button
              class="w-full text-left px-3 py-1.5 hover:bg-purple-50 text-gray-700 transition flex items-center gap-2"
              @click="handleMenuClick('edit')"
            >
              ✏️ 编辑
            </button>
            <button
              class="w-full text-left px-3 py-1.5 hover:bg-green-50 text-gray-700 transition flex items-center gap-2"
              @click="handleMenuClick('toggle')"
            >
              {{ toggleMenuLabel }}
            </button>
            <button
              v-if="!todo.Completed && !todo.Abandoned"
              class="w-full text-left px-3 py-1.5 hover:bg-orange-50 text-orange-600 transition flex items-center gap-2"
              @click="handleMenuClick('abandon')"
            >
              {{ isCourseTask ? '🚫 未上课' : '🚫 放弃' }}
            </button>
            <button
              v-if="todo.Abandoned"
              class="w-full text-left px-3 py-1.5 hover:bg-orange-50 text-orange-600 transition flex items-center gap-2"
              @click="handleMenuClick('unabandon')"
            >
              {{ isCourseTask ? '↩️ 撤销未上课' : '↩️ 恢复' }}
            </button>
            <button
              class="w-full text-left px-3 py-1.5 hover:bg-red-50 text-red-600 transition flex items-center gap-2"
              @click="handleMenuClick('delete')"
            >
              🗑️ 删除
            </button>
          </div>
        </Transition>
      </Teleport>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted, onUnmounted } from 'vue'
import type { Todo } from '@/api/todo'
import type { User } from '@/api/auth'
import { getPriorityInfo } from '@/utils/priority'
import { formatRelativeDate } from '@/utils/date'

const props = withDefaults(
  defineProps<{
    todo: Todo
    currentUserId: number
    familyUsers?: User[]
    hideAssignee?: boolean
    showCheckbox?: boolean
    isChecked?: boolean
  }>(),
  {
    hideAssignee: false,
  },
)

const emit = defineEmits<{
  (e: 'view', todo: Todo): void
  (e: 'edit', todo: Todo): void
  (e: 'toggle', todo: Todo): void
  (e: 'delete', todo: Todo): void
  (e: 'postpone', todo: Todo): void
  (e: 'abandon', todo: Todo): void
  (e: 'unabandon', todo: Todo): void
  (e: 'check', id: number): void
}>()

const priority = computed(() => getPriorityInfo(props.todo.Priority))

const overdueDays = computed(() => {
  if (!props.todo.DueDate || props.todo.Completed) return 0
  const due = new Date(props.todo.DueDate)
  due.setHours(0, 0, 0, 0)
  const today = new Date()
  today.setHours(0, 0, 0, 0)
  const diff = Math.round((today.getTime() - due.getTime()) / (1000 * 60 * 60 * 24))
  return diff > 0 ? diff : 0
})

const isOverdue = computed(() => {
  if (!props.todo.DueDate || props.todo.Completed || props.todo.Abandoned) {
    return false
  }
  const due = new Date(props.todo.DueDate)
  due.setHours(0, 0, 0, 0)
  const today = new Date()
  today.setHours(0, 0, 0, 0)
  return due < today
})

const barColor = computed(() => {
  if (props.todo.Abandoned) return '#9ca3af'
  if (isOverdue.value) return '#ef4444'
  return priority.value.color
})

const hasTags = computed(() => props.todo.Tags && props.todo.Tags.length > 0)

// 子任务进度
const completedItemCount = computed(() => {
  if (!props.todo.Items) return 0
  return props.todo.Items.filter((i) => i.Completed).length
})
const itemProgress = computed(() => {
  if (!props.todo.Items || props.todo.Items.length === 0) return 0
  return (completedItemCount.value / props.todo.Items.length) * 100
})

// 次行是否有任何元信息需要展示
const hasMeta = computed(() => {
  if (props.todo.Items && props.todo.Items.length > 0) return true
  if (props.todo.Category) return true
  if (hasTags.value) return true
  if (showAssignee.value) return true
  if (isOverdue.value && !props.todo.Abandoned && !props.todo.Completed) return true
  return false
})

const showAssignee = computed(() => {
  if (props.hideAssignee) return false
  return props.todo.AssigneeID !== props.currentUserId
})

const assigneeName = computed(() => {
  const u = props.familyUsers?.find((u) => u.ID === props.todo.AssigneeID)
  return u ? u.DisplayName : '未知'
})

const isCourseTask = computed(() => props.todo.IsCourseTask || false)

const toggleMenuLabel = computed(() => {
  if (props.todo.Abandoned) {
    return isCourseTask.value ? '已标记未上课' : '已放弃'
  }
  if (props.todo.Completed) {
    return isCourseTask.value ? '↩️ 撤销已上课' : '↩️ 取消完成'
  }
  return isCourseTask.value ? '✓ 标记已上课' : '✓ 标记完成'
})

const timeInfo = computed(() => {
  if (props.todo.Completed && props.todo.CompletedAt) {
    return {
      label: formatDateTime(props.todo.CompletedAt),
      color: 'text-green-600',
      prefix: props.todo.IsCourseTask ? '已上课' : '完成',
    }
  }

  if (props.todo.Abandoned && props.todo.AbandonedAt) {
    return {
      label: formatDateTime(props.todo.AbandonedAt),
      color: 'text-gray-400',
      prefix: props.todo.IsCourseTask ? '未上课' : '放弃',
    }
  }

  if (props.todo.DueDate) {
    return {
      label: formatRelativeDate(props.todo.DueDate),
      color: isOverdue.value ? 'text-red-500 font-medium' : 'text-gray-400',
      prefix: '',
    }
  }

  return null
})

function formatDateTime(s: string): string {
  const d = new Date(s)
  const now = new Date()
  const isToday = d.toDateString() === now.toDateString()
  if (isToday) {
    return d.toLocaleTimeString('zh-CN', { hour: '2-digit', minute: '2-digit' })
  }
  return (
    d.toLocaleDateString('zh-CN', { month: 'numeric', day: 'numeric' }) +
    ' ' +
    d.toLocaleTimeString('zh-CN', { hour: '2-digit', minute: '2-digit' })
  )
}

function toggle() {
  if (props.todo.Abandoned) return
  emit('toggle', props.todo)
}

// ============ 三点菜单 ============

const menuBtnRef = ref<HTMLElement>()
const menuContentRef = ref<HTMLElement>()
const showMenu = ref(false)
const menuStyle = ref<{ top: string; left: string }>({ top: '0px', left: '0px' })

const MENU_WIDTH = 128
const MENU_HEIGHT = 140

function updateMenuPosition() {
  if (!menuBtnRef.value) return
  const rect = menuBtnRef.value.getBoundingClientRect()

  let left = rect.right - MENU_WIDTH
  if (left < 8) left = 8
  if (left + MENU_WIDTH > window.innerWidth - 8) {
    left = window.innerWidth - MENU_WIDTH - 8
  }

  const spaceBelow = window.innerHeight - rect.bottom
  const dropUp = spaceBelow < MENU_HEIGHT + 12
  const top = dropUp ? rect.top - MENU_HEIGHT - 4 : rect.bottom + 4

  menuStyle.value = {
    top: `${top}px`,
    left: `${left}px`,
  }
}

function toggleMenu() {
  if (!showMenu.value) {
    updateMenuPosition()
  }
  showMenu.value = !showMenu.value
}

function handleMenuClick(action: 'edit' | 'toggle' | 'delete' | 'abandon' | 'unabandon') {
  showMenu.value = false
  switch (action) {
    case 'edit':
      emit('edit', props.todo)
      break
    case 'toggle':
      emit('toggle', props.todo)
      break
    case 'delete':
      emit('delete', props.todo)
      break
    case 'abandon':
      emit('abandon', props.todo)
      break
    case 'unabandon':
      emit('unabandon', props.todo)
      break
  }
}

function handleDocumentClick(e: MouseEvent) {
  const target = e.target as Node
  if (menuBtnRef.value?.contains(target)) return
  if (menuContentRef.value?.contains(target)) return
  showMenu.value = false
}

function handleScrollOrResize() {
  if (showMenu.value) showMenu.value = false
}

onMounted(() => {
  document.addEventListener('click', handleDocumentClick)
  window.addEventListener('scroll', handleScrollOrResize, true)
  window.addEventListener('resize', handleScrollOrResize)
})

onUnmounted(() => {
  document.removeEventListener('click', handleDocumentClick)
  window.removeEventListener('scroll', handleScrollOrResize, true)
  window.removeEventListener('resize', handleScrollOrResize)
})
</script>
