<template>
  <div :class="[
    'group flex items-start gap-3 p-3 rounded-xl border transition',
    todo.Completed
      ? 'bg-gray-50 border-gray-100 opacity-60'
      : isOverdue
        ? 'bg-red-50/30 border-red-100 hover:border-red-200'
        : 'bg-white border-gray-100 hover:border-purple-200 hover:shadow-sm',
  ]">
    <!-- 复选框 -->
    <button @click.stop="toggle" :class="[
      'flex-shrink-0 w-5 h-5 mt-0.5 rounded-md border-2 flex items-center justify-center transition cursor-pointer',
      todo.Completed
        ? 'bg-green-500 border-green-500 text-white'
        : 'border-gray-300 hover:border-purple-400',
    ]">
      <span v-if="todo.Completed" class="text-xs">✓</span>
    </button>

    <!-- 优先级色条 -->
    <span class="flex-shrink-0 w-1 rounded-full self-stretch mt-0.5 mb-0.5" :style="{ backgroundColor: barColor }"
      :title="priority.name"></span>

    <!-- 内容区 -->
    <div class="flex-1 min-w-0">
      <div class="flex items-start justify-between gap-3">
        <!-- 左侧 -->
        <div class="flex-1 min-w-0 cursor-pointer" @click="$emit('view', todo)">
          <div class="flex items-center gap-2 min-w-0">
            <span :class="[
              'text-sm font-medium truncate',
              todo.Abandoned ? 'text-gray-400 line-through italic' :
                todo.Completed ? 'text-gray-400' : 'text-gray-800',
            ]">
              {{ todo.Title }}
            </span>
            <span v-if="todo.Abandoned"
              class="flex-shrink-0 text-xs font-medium text-gray-500 bg-gray-200 px-1.5 py-0.5 rounded">
              {{ isCourseTask ? '未上课' : '已放弃' }}
            </span>
            <span v-if="isOverdue"
              class="flex-shrink-0 text-xs font-medium text-red-600 bg-red-100 px-1.5 py-0.5 rounded">
              逾期 {{ overdueDays }} 天
            </span>
          </div>

          <div v-if="showAssignee" class="mt-1.5 text-xs text-gray-400 flex items-center gap-1">
            <span>👤</span>
            <span>{{ assigneeName }}</span>
          </div>
        </div>

        <!-- 右侧 -->
        <div class="flex items-center gap-1.5 flex-shrink-0">
          <template v-if="hasTags">
            <span v-for="tag in todo.Tags" :key="tag.ID" class="text-xs px-2 py-0.5 rounded-full whitespace-nowrap"
              :style="{
                backgroundColor: (tag.Color || '#636e72') + '15',
                color: tag.Color || '#636e72',
              }">
              #{{ tag.Name }}
            </span>
          </template>

          <span v-if="todo.Category"
            class="inline-flex items-center gap-1 text-xs px-2 py-0.5 rounded-full whitespace-nowrap" :style="{
              backgroundColor: (todo.Category.Color || '#7c3aed') + '15',
              color: todo.Category.Color || '#7c3aed',
            }">
            <span v-if="todo.Category.Icon">{{ todo.Category.Icon }}</span>
            {{ todo.Category.Name }}
          </span>

          <template v-if="isOverdue">
            <button @click.stop="$emit('postpone', todo)"
              class="text-xs text-orange-500 hover:text-orange-600 hover:bg-orange-50 transition px-2 py-1 rounded-md flex items-center gap-0.5 whitespace-nowrap"
              title="顺延到今天">
              📅 顺延
            </button>
          </template>
          <span v-else-if="todo.DueDate" class="text-xs text-gray-400 whitespace-nowrap">
            {{ formatDueDate(todo.DueDate) }}
          </span>

          <!-- 三点菜单按钮 -->
          <div class="relative" ref="menuRef">
            <button ref="menuBtnRef" @click.stop="toggleMenu"
              class="text-gray-400 hover:text-gray-600 hover:bg-gray-100 transition w-6 h-6 rounded-md flex items-center justify-center text-base leading-none"
              title="更多操作">
              ⋮
            </button>
          </div>

          <!-- 菜单本体：Teleport 到 body -->
          <Teleport to="body">
            <Transition enter-active-class="transition duration-150 ease-out" enter-from-class="opacity-0"
              enter-to-class="opacity-100" leave-active-class="transition duration-100 ease-in"
              leave-from-class="opacity-100" leave-to-class="opacity-0">
              <div v-if="showMenu" ref="menuContentRef"
                class="fixed w-32 bg-white rounded-xl shadow-xl border border-gray-100 py-1 text-sm z-[200]"
                :style="menuStyle" @click.stop>
                <button @click="handleMenuClick('edit')"
                  class="w-full text-left px-3 py-1.5 hover:bg-purple-50 text-gray-700 transition flex items-center gap-2">
                  ✏️ 编辑
                </button>
                <button @click="handleMenuClick('toggle')"
                  class="w-full text-left px-3 py-1.5 hover:bg-green-50 text-gray-700 transition flex items-center gap-2">
                  {{ toggleMenuLabel }}
                </button>
                <button v-if="!todo.Completed && !todo.Abandoned" @click="handleMenuClick('abandon')"
                  class="w-full text-left px-3 py-1.5 hover:bg-orange-50 text-orange-600 transition flex items-center gap-2">
                  {{ isCourseTask ? '🚫 未上课' : '🚫 放弃' }}
                </button>
                <button v-if="todo.Abandoned" @click="handleMenuClick('unabandon')" class="...">
                  {{ isCourseTask ? '↩️ 撤销未上课' : '↩️ 恢复' }}
                </button>
                <button @click="handleMenuClick('delete')"
                  class="w-full text-left px-3 py-1.5 hover:bg-red-50 text-red-600 transition flex items-center gap-2">
                  🗑️ 删除
                </button>
              </div>
            </Transition>
          </Teleport>

        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted, onUnmounted } from 'vue'
import type { Todo } from '@/api/todo'
import type { User } from '@/api/auth'
import { getPriorityInfo } from '@/utils/priority'

const props = withDefaults(defineProps<{
  todo: Todo
  currentUserId: number
  familyUsers?: User[]
  hideAssignee?: boolean
}>(), {
  hideAssignee: false,
})

const emit = defineEmits<{
  (e: 'view', todo: Todo): void         // 进详情页
  (e: 'edit', todo: Todo): void         // 进编辑页
  (e: 'toggle', todo: Todo): void
  (e: 'delete', todo: Todo): void
  (e: 'postpone', todo: Todo): void
  (e: 'abandon', todo: Todo): void
  (e: 'unabandon', todo: Todo): void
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

const isOverdue = computed(() => overdueDays.value > 0)
const barColor = computed(() => {
  if (props.todo.Abandoned) return '#9ca3af'
  if (isOverdue.value) return '#ef4444'
  return priority.value.color
})

const hasTags = computed(() => props.todo.Tags && props.todo.Tags.length > 0)
const showAssignee = computed(() => {
  if (props.hideAssignee) return false
  return props.todo.AssigneeID !== props.currentUserId
})

const assigneeName = computed(() => {
  const u = props.familyUsers?.find(u => u.ID === props.todo.AssigneeID)
  return u ? u.DisplayName : '未知'
})

function formatDueDate(dateStr: string): string {
  const d = new Date(dateStr)
  const today = new Date()
  today.setHours(0, 0, 0, 0)
  const dOnly = new Date(d)
  dOnly.setHours(0, 0, 0, 0)

  const diffDays = Math.round((dOnly.getTime() - today.getTime()) / (1000 * 60 * 60 * 24))
  if (diffDays === 0) return '今天'
  if (diffDays === 1) return '明天'
  if (diffDays === -1) return '昨天'
  if (diffDays > 1 && diffDays <= 7) return `${diffDays}天后`
  if (diffDays < -1 && diffDays >= -7) return `${-diffDays}天前`

  return `${d.getMonth() + 1}/${d.getDate()}`
}

const isCourseTask = computed(() => props.todo.IsCourseTask || false)

// 完成按钮文案
const completeLabel = computed(() =>
  isCourseTask.value ? '已上课' : '完成'
)

// 放弃按钮文案
const abandonLabel = computed(() =>
  isCourseTask.value ? '未上课' : '放弃'
)

// 三点菜单"标记完成"项的文案
const toggleMenuLabel = computed(() => {
  if (props.todo.Completed) {
    return isCourseTask.value ? '↩️ 取消已上课' : '↩️ 取消完成'
  }
  return isCourseTask.value ? '✓ 标记已上课' : '✓ 标记完成'
})

function toggle() {
  emit('toggle', props.todo)
}

// ============ 三点菜单 ============

const menuBtnRef = ref<HTMLElement>()
const menuContentRef = ref<HTMLElement>()
const showMenu = ref(false)
const menuStyle = ref<{ top: string; left: string }>({ top: '0px', left: '0px' })

const MENU_WIDTH = 128   // w-32 = 8rem = 128px
const MENU_HEIGHT = 140  // 大约高度，用于判断方向

function updateMenuPosition() {
  if (!menuBtnRef.value) return
  const rect = menuBtnRef.value.getBoundingClientRect()

  // 默认对齐到按钮右边
  let left = rect.right - MENU_WIDTH
  // 防止溢出左边界
  if (left < 8) left = 8
  // 防止溢出右边界
  if (left + MENU_WIDTH > window.innerWidth - 8) {
    left = window.innerWidth - MENU_WIDTH - 8
  }

  // 判断向上还是向下
  const spaceBelow = window.innerHeight - rect.bottom
  const dropUp = spaceBelow < MENU_HEIGHT + 12

  const top = dropUp
    ? rect.top - MENU_HEIGHT - 4
    : rect.bottom + 4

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
    case 'edit': emit('edit', props.todo); break
    case 'toggle': emit('toggle', props.todo); break
    case 'delete': emit('delete', props.todo); break
    case 'abandon': emit('abandon', props.todo); break
    case 'unabandon': emit('unabandon', props.todo); break
  }
}

// 点击外部关闭
function handleDocumentClick(e: MouseEvent) {
  const target = e.target as Node
  // 点在按钮上或菜单内都不关
  if (menuBtnRef.value?.contains(target)) return
  if (menuContentRef.value?.contains(target)) return
  showMenu.value = false
}

// 滚动或 resize 时关闭菜单（避免位置错乱）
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