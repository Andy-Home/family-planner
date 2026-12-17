<template>
  <div ref="wrapperRef" class="relative">
    <!-- 触发按钮 -->
    <button
      type="button"
      class="w-full flex items-center justify-between gap-2 rounded-xl border border-gray-200 bg-white px-3 py-2.5 text-sm text-left transition hover:border-purple-300 focus:outline-none focus:border-purple-400 focus:ring-2 focus:ring-purple-200"
      :class="{ 'border-purple-400 ring-2 ring-purple-200': isOpen }"
      @click="toggle"
    >
      <span class="flex items-center gap-2">
        <span class="text-purple-500">📅</span>
        <span
          :class="
            modelValue ? 'text-gray-800 whitespace-nowrap' : 'text-gray-400 whitespace-nowrap'
          "
        >
          {{ displayText }}
        </span>
      </span>
      <span class="text-gray-400 text-xs transition-transform" :class="{ 'rotate-180': isOpen }"
        >▼</span
      >
    </button>

    <!-- 弹出面板 -->
    <Transition
      enter-active-class="transition duration-150 ease-out"
      enter-from-class="opacity-0 -translate-y-1"
      enter-to-class="opacity-100 translate-y-0"
      leave-active-class="transition duration-100 ease-in"
      leave-from-class="opacity-100"
      leave-to-class="opacity-0"
    >
      <div
        v-if="isOpen"
        class="absolute z-50 mt-2 w-72 rounded-2xl border border-gray-100 bg-white shadow-xl p-4"
      >
        <!-- 月份切换 -->
        <div class="flex items-center justify-between mb-3">
          <button
            type="button"
            class="w-8 h-8 flex items-center justify-center rounded-lg text-gray-500 hover:bg-gray-100 transition"
            @click="prevMonth"
          >
            ◀
          </button>
          <div class="text-sm font-semibold text-gray-800">
            {{ viewYear }}年{{ viewMonth + 1 }}月
          </div>
          <button
            type="button"
            class="w-8 h-8 flex items-center justify-center rounded-lg text-gray-500 hover:bg-gray-100 transition"
            @click="nextMonth"
          >
            ▶
          </button>
        </div>

        <!-- 星期表头 -->
        <div class="grid grid-cols-7 mb-1">
          <div
            v-for="d in weekdays"
            :key="d"
            class="text-center text-xs font-medium text-gray-400 py-1"
          >
            {{ d }}
          </div>
        </div>

        <!-- 日期网格 -->
        <div class="grid grid-cols-7 gap-0.5">
          <button
            v-for="day in calendarDays"
            :key="day.key"
            type="button"
            :class="[
              'aspect-square flex items-center justify-center text-sm rounded-lg transition',
              day.isCurrentMonth ? 'text-gray-700 hover:bg-purple-50' : 'text-gray-300',
              day.isSelected ? 'bg-purple-600 text-white hover:bg-purple-700 font-semibold' : '',
              !day.isSelected && day.isToday
                ? 'ring-1 ring-purple-400 text-purple-600 font-semibold'
                : '',
            ]"
            @click="selectDay(day)"
          >
            {{ day.day }}
          </button>
        </div>

        <!-- 快捷操作 -->
        <div class="flex items-center justify-between mt-3 pt-3 border-t border-gray-100">
          <button
            type="button"
            class="text-xs text-purple-600 hover:text-purple-800 font-medium"
            @click="selectToday"
          >
            今天
          </button>
          <button
            type="button"
            class="text-xs text-gray-500 hover:text-gray-700 font-medium"
            @click="clear"
          >
            清空
          </button>
        </div>
      </div>
    </Transition>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted, onUnmounted, watch } from 'vue'

const props = defineProps<{
  modelValue: string // 格式 YYYY-MM-DD，空字符串表示未选择
}>()

const emit = defineEmits<{
  (e: 'update:modelValue', value: string): void
}>()

const wrapperRef = ref<HTMLElement>()
const isOpen = ref(false)

// 视图年月（用于日历显示）
const today = new Date()
const viewYear = ref(today.getFullYear())
const viewMonth = ref(today.getMonth())

const weekdays = ['日', '一', '二', '三', '四', '五', '六']

// 显示文本
const displayText = computed(() => {
  if (!props.modelValue) return '请选择日期'
  const d = new Date(props.modelValue + 'T00:00:00')
  const weekMap = ['周日', '周一', '周二', '周三', '周四', '周五', '周六']
  return `${d.getFullYear()}年${d.getMonth() + 1}月${d.getDate()}日 ${weekMap[d.getDay()]}`
})

// 日历日期生成
interface CalendarDay {
  key: string
  day: number
  date: Date
  isCurrentMonth: boolean
  isToday: boolean
  isSelected: boolean
}

const calendarDays = computed<CalendarDay[]>(() => {
  const year = viewYear.value
  const month = viewMonth.value
  const firstDay = new Date(year, month, 1).getDay()
  const daysInMonth = new Date(year, month + 1, 0).getDate()
  const prevMonthDays = new Date(year, month, 0).getDate()

  const selectedDate = props.modelValue ? new Date(props.modelValue + 'T00:00:00') : null
  const todayDate = new Date()
  const result: CalendarDay[] = []

  // 上月补位
  for (let i = firstDay - 1; i >= 0; i--) {
    const day = prevMonthDays - i
    const date = new Date(year, month - 1, day)
    result.push({
      key: `prev-${day}`,
      day,
      date,
      isCurrentMonth: false,
      isToday: false,
      isSelected: false,
    })
  }

  // 本月
  for (let d = 1; d <= daysInMonth; d++) {
    const date = new Date(year, month, d)
    const isToday =
      date.getFullYear() === todayDate.getFullYear() &&
      date.getMonth() === todayDate.getMonth() &&
      date.getDate() === todayDate.getDate()
    const isSelected =
      selectedDate !== null &&
      date.getFullYear() === selectedDate.getFullYear() &&
      date.getMonth() === selectedDate.getMonth() &&
      date.getDate() === selectedDate.getDate()
    result.push({
      key: `${year}-${month}-${d}`,
      day: d,
      date,
      isCurrentMonth: true,
      isToday,
      isSelected,
    })
  }

  // 下月补位
  const totalCells = result.length
  const remaining = (7 - (totalCells % 7)) % 7
  for (let i = 1; i <= remaining; i++) {
    const date = new Date(year, month + 1, i)
    result.push({
      key: `next-${i}`,
      day: i,
      date,
      isCurrentMonth: false,
      isToday: false,
      isSelected: false,
    })
  }

  return result
})

// 打开时同步视图到当前选中月份
function toggle() {
  if (!isOpen.value) {
    if (props.modelValue) {
      const d = new Date(props.modelValue + 'T00:00:00')
      viewYear.value = d.getFullYear()
      viewMonth.value = d.getMonth()
    } else {
      const now = new Date()
      viewYear.value = now.getFullYear()
      viewMonth.value = now.getMonth()
    }
  }
  isOpen.value = !isOpen.value
}

function prevMonth() {
  if (viewMonth.value === 0) {
    viewMonth.value = 11
    viewYear.value--
  } else {
    viewMonth.value--
  }
}

function nextMonth() {
  if (viewMonth.value === 11) {
    viewMonth.value = 0
    viewYear.value++
  } else {
    viewMonth.value++
  }
}

function selectDay(day: CalendarDay) {
  const y = day.date.getFullYear()
  const m = String(day.date.getMonth() + 1).padStart(2, '0')
  const d = String(day.date.getDate()).padStart(2, '0')
  emit('update:modelValue', `${y}-${m}-${d}`)
  isOpen.value = false
}

function selectToday() {
  const now = new Date()
  const y = now.getFullYear()
  const m = String(now.getMonth() + 1).padStart(2, '0')
  const d = String(now.getDate()).padStart(2, '0')
  emit('update:modelValue', `${y}-${m}-${d}`)
  isOpen.value = false
}

function clear() {
  emit('update:modelValue', '')
  isOpen.value = false
}

// 点击外部关闭
function handleClickOutside(e: MouseEvent) {
  if (wrapperRef.value && !wrapperRef.value.contains(e.target as Node)) {
    isOpen.value = false
  }
}

// ESC 关闭
function handleKeydown(e: KeyboardEvent) {
  if (e.key === 'Escape') isOpen.value = false
}

onMounted(() => {
  document.addEventListener('mousedown', handleClickOutside)
  document.addEventListener('keydown', handleKeydown)
})

onUnmounted(() => {
  document.removeEventListener('mousedown', handleClickOutside)
  document.removeEventListener('keydown', handleKeydown)
})

// 外部修改值时，如果变了，重新同步视图
watch(
  () => props.modelValue,
  (val) => {
    if (val) {
      const d = new Date(val + 'T00:00:00')
      viewYear.value = d.getFullYear()
      viewMonth.value = d.getMonth()
    }
  },
)
</script>
