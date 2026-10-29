<template>
  <div class="max-w-5xl mx-auto space-y-4">
    <div class="flex items-center gap-2 text-sm text-gray-500">
      <router-link
        to="/"
        class="hover:text-purple-600"
      >
        🏠 首页
      </router-link>
      <span>/</span>
      <router-link
        to="/courses"
        class="hover:text-purple-600"
      >
        📚 课时管理
      </router-link>
      <span>/</span>
      <span class="text-gray-700 font-medium">📋 全部记录</span>
    </div>

    <div class="bg-white rounded-2xl shadow-md border border-gray-100 p-6">
      <!-- 过滤器 + 视图切换 -->
      <div class="flex flex-wrap items-center gap-3 mb-4">
        <!-- 孩子 -->
        <select
          v-model.number="filterChildId"
          class="rounded-xl border-gray-200 focus:border-purple-400 focus:ring-2 focus:ring-purple-200 transition p-2 text-sm"
        >
          <option :value="0">
            全部孩子
          </option>
          <option
            v-for="u in childUsers"
            :key="u.ID"
            :value="u.ID"
          >
            {{ u.DisplayName }}
          </option>
        </select>

        <!-- 课程 -->
        <select
          v-model="filterCourse"
          class="w-52 rounded-xl border-gray-200 focus:border-purple-400 focus:ring-2 focus:ring-purple-200 transition p-2 text-sm"
        >
          <option value="all">
            全部课程
          </option>
          <option
            v-for="c in availableCourses"
            :key="c.ID"
            :value="String(c.ID)"
          >
            {{ c.CourseName }}{{ c.ChildName ? ' · ' + c.ChildName : '' }}
          </option>
        </select>

        <!-- 类型 -->
        <select
          v-model="filterType"
          class="rounded-xl border-gray-200 focus:border-purple-400 focus:ring-2 focus:ring-purple-200 transition p-2 text-sm"
        >
          <option value="all">
            全部类型
          </option>
          <option value="hourly">
            课时记录
          </option>
          <option value="visit">
            周期卡打卡
          </option>
        </select>

        <div class="flex-1" />

        <div class="flex gap-1 bg-gray-100 rounded-xl p-1">
          <button
            :class="[
              'px-4 py-1.5 rounded-lg font-medium text-sm',
              viewMode === 'list'
                ? 'bg-white shadow text-purple-600'
                : 'text-gray-500 hover:text-gray-700',
            ]"
            @click="viewMode = 'list'"
          >
            📋 列表
          </button>
          <button
            :class="[
              'px-4 py-1.5 rounded-lg font-medium text-sm',
              viewMode === 'calendar'
                ? 'bg-white shadow text-purple-600'
                : 'text-gray-500 hover:text-gray-700',
            ]"
            @click="viewMode = 'calendar'"
          >
            📅 日历
          </button>
        </div>
      </div>

      <!-- 加载中 -->
      <div
        v-if="loading"
        class="text-center py-8 text-gray-400"
      >
        加载中...
      </div>

      <!-- ============ 列表视图 ============ -->
      <div v-else-if="viewMode === 'list'">
        <div
          v-if="filteredTimeline.length === 0"
          class="text-center py-8 text-gray-400"
        >
          没有符合条件的记录
        </div>
        <div
          v-else
          class="space-y-2"
        >
          <div
            v-for="record in filteredTimeline"
            :key="record.id"
            class="flex items-center gap-3 p-3 border border-gray-100 rounded-xl hover:bg-purple-50/30 transition"
          >
            <!-- 图标 -->
            <span class="text-xl flex-shrink-0">{{ getIcon(record) }}</span>

            <!-- 主体信息 -->
            <div class="flex-1 min-w-0">
              <div class="flex items-center gap-2 flex-wrap">
                <span class="font-medium text-sm text-gray-800 truncate">
                  {{ record.courseName }}
                </span>
                <span class="text-xs text-gray-400">· {{ record.childName }}</span>
                <span
                  v-if="record.type === 'visit' && record.sourceType === 'todo'"
                  class="text-[10px] px-1.5 py-0.5 rounded bg-purple-100 text-purple-600"
                >
                  待办
                </span>
              </div>
              <div class="text-xs text-gray-400 mt-0.5">
                {{ formatDateOnly(record.timestamp) }}
                <span v-if="record.note"> · {{ record.note }}</span>
              </div>
            </div>

            <!-- 数值区 -->
            <div class="text-right flex-shrink-0 min-w-[80px]">
              <template v-if="record.type === 'transaction'">
                <div
                  :class="record.changeAmount! > 0 ? 'text-green-600' : 'text-red-500'"
                  class="font-bold text-sm"
                >
                  {{ record.changeAmount! > 0 ? '+' : '' }}{{ record.changeAmount }} 节
                </div>
                <div class="text-xs text-gray-400">
                  {{ getTransactionTypeLabel(record.transactionType!) }}
                  <span v-if="record.paidAmount"> · ¥{{ record.paidAmount }}</span>
                </div>
              </template>
              <template v-else>
                <div class="text-purple-600 font-bold text-sm">
                  ✓ 打卡
                </div>
                <div class="text-xs text-gray-400">
                  周期卡
                </div>
              </template>
            </div>

            <!-- 操作 -->
            <div class="flex-shrink-0 flex items-center gap-1 ml-2">
              <button
                v-if="record.type === 'transaction'"
                class="text-purple-600 hover:text-purple-800 text-xs font-medium px-1.5 py-0.5 rounded hover:bg-purple-50"
                title="编辑"
                @click="openEditTxModal(record)"
              >
                ✏️
              </button>
              <button
                class="text-red-500 hover:text-red-700 text-xs font-medium px-1.5 py-0.5 rounded hover:bg-red-50"
                title="删除"
                @click="confirmDelete(record)"
              >
                🗑️
              </button>
            </div>
          </div>
        </div>
      </div>

      <!-- ============ 日历视图 ============ -->
      <div v-else>
        <!-- 月份切换 -->
        <div class="flex items-center justify-between mb-4">
          <button
            class="p-2 rounded-full hover:bg-gray-100 transition"
            @click="prevMonth"
          >
            ◀
          </button>
          <span class="text-lg font-semibold">{{ currentYear }}年{{ currentMonth + 1 }}月</span>
          <button
            class="p-2 rounded-full hover:bg-gray-100 transition"
            @click="nextMonth"
          >
            ▶
          </button>
        </div>

        <!-- 星期表头 -->
        <div class="grid grid-cols-7 gap-1 mb-2">
          <div
            v-for="day in weekDays"
            :key="day"
            class="text-center text-sm font-medium text-gray-500 py-1"
          >
            {{ day }}
          </div>
        </div>

        <!-- 日历网格 -->
        <div class="grid grid-cols-7 gap-1">
          <div
            v-for="day in calendarDays"
            :key="day.key"
            class="min-h-[64px] p-1 border border-gray-100 rounded-lg bg-gray-50/50 hover:bg-gray-100 transition cursor-pointer"
            :class="{
              'bg-purple-50 border-purple-300': day.isToday,
              'bg-purple-100 border-purple-400': day.isSelected,
              'opacity-40': !day.isCurrentMonth,
            }"
            @click="selectDate(day.date)"
          >
            <div class="text-xs font-medium">
              {{ day.day }}
            </div>
            <div class="mt-1 flex flex-wrap gap-0.5">
              <span
                v-for="(tag, idx) in day.tags"
                :key="idx"
                class="inline-block text-[10px] font-bold px-1.5 py-0.5 rounded-full"
                :style="{ backgroundColor: tag.color + '20', color: tag.color }"
              >
                {{ tag.label }}
              </span>
            </div>
          </div>
        </div>

        <!-- 选中日期详情 -->
        <div
          v-if="selectedDateRecords.length > 0"
          class="mt-4 p-3 bg-purple-50 rounded-xl border border-purple-200"
        >
          <div class="font-semibold text-sm text-purple-800 mb-2">
            📅 {{ selectedDateStr }} 的记录（{{ selectedDateRecords.length }}）
          </div>
          <div class="space-y-2 max-h-72 overflow-y-auto">
            <div
              v-for="record in selectedDateRecords"
              :key="record.id"
              class="flex items-center gap-3 p-2 bg-white rounded-lg shadow-sm"
            >
              <span class="text-lg flex-shrink-0">{{ getIcon(record) }}</span>
              <div class="flex-1 min-w-0">
                <div class="text-sm flex items-center gap-2 flex-wrap">
                  <span class="font-medium text-gray-800">{{ record.courseName }}</span>
                  <span class="text-xs text-gray-400">· {{ record.childName }}</span>
                </div>
              </div>
              <div class="text-right flex-shrink-0">
                <template v-if="record.type === 'transaction'">
                  <span
                    :class="record.changeAmount! > 0 ? 'text-green-600' : 'text-red-500'"
                    class="font-bold text-sm"
                  >
                    {{ record.changeAmount! > 0 ? '+' : '' }}{{ record.changeAmount }}
                  </span>
                </template>
                <template v-else>
                  <span class="text-purple-600 font-bold text-sm">✓</span>
                </template>
              </div>
              <div class="flex-shrink-0 flex items-center gap-1">
                <button
                  v-if="record.type === 'transaction'"
                  class="text-purple-600 hover:text-purple-800 text-xs"
                  @click="openEditTxModal(record)"
                >
                  ✏️
                </button>
                <button
                  class="text-red-500 hover:text-red-700 text-xs"
                  @click="confirmDelete(record)"
                >
                  🗑️
                </button>
              </div>
            </div>
          </div>
        </div>
        <div
          v-else-if="selectedDate"
          class="mt-4 text-center text-gray-400 text-sm"
        >
          当天没有记录
        </div>
      </div>

      <!-- 操作按钮 -->
      <div class="flex flex-wrap gap-3 mt-6">
        <button
          class="py-2 px-4 rounded-xl font-medium transition flex items-center justify-center gap-2 border-2 border-purple-600 text-purple-600 hover:bg-purple-600 hover:text-white"
          @click="exportData"
        >
          📤 导出数据
        </button>
      </div>

      <!-- 编辑交易弹窗 -->
      <TransactionEditModal
        v-model="showEditTxModal"
        :transaction="editingTx"
        :course-id="editingTx?.CourseID || 0"
        @updated="onTxUpdated"
      />
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted, watch } from 'vue'
import {
  listAllCourses,
  getTransactions,
  deleteTransaction,
  listVisits,
  deleteVisit,
} from '@/api/course'
import { listUsers, type User } from '@/api/auth'
import TransactionEditModal from '@/views/course/components/TransactionEditModal.vue'
import { getTransactionTypeLabel } from '@/utils/transaction'
import type { Course, CourseTransaction } from '@/api/course'
import { toast } from '@/composables/useToast'
import { formatDateOnly } from '@/utils/date'

// ============ 统一时间线类型 ============

interface TimelineRecord {
  id: string // 'tx-123' 或 'visit-456'
  type: 'transaction' | 'visit'
  recordId: number // 原始 ID
  courseId: number
  courseName: string
  childId: number
  childName: string
  timestamp: string // ISO

  // transaction 专属
  transactionType?: string // add / gift / consume
  changeAmount?: number
  paidAmount?: number

  // visit 专属
  sourceType?: string // manual / todo

  note: string
}

// ============ 状态 ============

const courses = ref<Course[]>([])
const childUsers = ref<User[]>([])
const timeline = ref<TimelineRecord[]>([])
const loading = ref(false)

// 过滤
const filterChildId = ref(0)
const filterCourse = ref('all')
const filterType = ref<'all' | 'hourly' | 'visit'>('all')

const viewMode = ref<'list' | 'calendar'>('list')

const currentYear = ref(new Date().getFullYear())
const currentMonth = ref(new Date().getMonth())
const selectedDate = ref<Date | null>(null)

const weekDays = ['日', '一', '二', '三', '四', '五', '六']

// ============ 过滤 ============

// 当前过滤条件下可选的课程
const availableCourses = computed(() => {
  let list = courses.value
  if (filterChildId.value > 0) {
    list = list.filter((c) => c.ChildUserID === filterChildId.value)
  }
  return list
})

// 当前过滤条件下可选课程的 ID 集合
const currentCourseIds = computed(() => new Set(availableCourses.value.map((c) => c.ID)))

// 过滤后的时间线
const filteredTimeline = computed(() => {
  return timeline.value.filter((r) => {
    // 课程（含孩子）过滤
    if (!currentCourseIds.value.has(r.courseId)) return false

    // 课程指定过滤
    if (filterCourse.value !== 'all' && r.courseId !== Number(filterCourse.value)) {
      return false
    }

    // 类型过滤
    if (filterType.value === 'hourly' && r.type !== 'transaction') return false
    if (filterType.value === 'visit' && r.type !== 'visit') return false

    return true
  })
})

// ============ 日历 ============

const calendarDays = computed(() => {
  const year = currentYear.value
  const month = currentMonth.value
  const firstDay = new Date(year, month, 1).getDay()
  const daysInMonth = new Date(year, month + 1, 0).getDate()
  const today = new Date()

  // 按日期分组
  const byDate: Record<number, TimelineRecord[]> = {}
  for (const r of filteredTimeline.value) {
    const d = new Date(r.timestamp)
    if (d.getFullYear() === year && d.getMonth() === month) {
      const key = d.getDate()
      if (!byDate[key]) byDate[key] = []
      byDate[key].push(r)
    }
  }

  const days: any[] = []
  const prevMonthDays = new Date(year, month, 0).getDate()
  for (let i = firstDay - 1; i >= 0; i--) {
    const day = prevMonthDays - i
    days.push({
      key: `prev-${day}`,
      day,
      date: new Date(year, month - 1, day),
      isCurrentMonth: false,
      isToday: false,
      isSelected: false,
      tags: [],
    })
  }
  for (let d = 1; d <= daysInMonth; d++) {
    const date = new Date(year, month, d)
    const isToday = date.toDateString() === today.toDateString()
    const isSelected = selectedDate.value?.toDateString() === date.toDateString()
    const records = byDate[d] || []

    // 聚合标签
    const tags: { label: string; color: string }[] = []
    // 课时交易聚合
    const txStats: { purchase: number; consume: number } = { purchase: 0, consume: 0 }
    let visitCount = 0
    for (const r of records) {
      if (r.type === 'transaction') {
        if (r.changeAmount! > 0) txStats.purchase += r.changeAmount!
        else txStats.consume += Math.abs(r.changeAmount!)
      } else {
        visitCount++
      }
    }
    if (txStats.purchase > 0) tags.push({ label: `+${txStats.purchase}`, color: '#10b981' })
    if (txStats.consume > 0) tags.push({ label: `-${txStats.consume}`, color: '#ef4444' })
    if (visitCount > 0) tags.push({ label: `✓${visitCount}`, color: '#7c3aed' })

    days.push({
      key: `${year}-${month}-${d}`,
      day: d,
      date,
      isCurrentMonth: true,
      isToday,
      isSelected,
      tags: tags.slice(0, 3),
    })
  }
  const totalCells = days.length
  const remaining = (7 - (totalCells % 7)) % 7
  for (let i = 1; i <= remaining; i++) {
    days.push({
      key: `next-${i}`,
      day: i,
      date: new Date(year, month + 1, i),
      isCurrentMonth: false,
      isToday: false,
      isSelected: false,
      tags: [],
    })
  }
  return days
})

const selectedDateRecords = computed(() => {
  if (!selectedDate.value) return []
  const y = selectedDate.value.getFullYear()
  const m = selectedDate.value.getMonth()
  const d = selectedDate.value.getDate()
  return filteredTimeline.value
    .filter((r) => {
      const dd = new Date(r.timestamp)
      return dd.getFullYear() === y && dd.getMonth() === m && dd.getDate() === d
    })
    .sort((a, b) => new Date(b.timestamp).getTime() - new Date(a.timestamp).getTime())
})

const selectedDateStr = computed(() => {
  if (!selectedDate.value) return ''
  const d = selectedDate.value
  return `${d.getFullYear()}年${d.getMonth() + 1}月${d.getDate()}日`
})

const prevMonth = () => {
  if (currentMonth.value === 0) {
    currentMonth.value = 11
    currentYear.value--
  } else currentMonth.value--
  selectedDate.value = null
}

const nextMonth = () => {
  if (currentMonth.value === 11) {
    currentMonth.value = 0
    currentYear.value++
  } else currentMonth.value++
  selectedDate.value = null
}

const selectDate = (date: Date) => {
  selectedDate.value = date
}

// ============ 展示辅助 ============

const getIcon = (r: TimelineRecord) => {
  if (r.type === 'visit') return '📅'
  if (r.transactionType === 'add') return '💰'
  if (r.transactionType === 'gift') return '🎁'
  if (r.transactionType === 'consume') return '📝'
  return '•'
}

// ============ 编辑 / 删除 ============

const showEditTxModal = ref(false)
const editingTx = ref<CourseTransaction | null>(null)

const openEditTxModal = (record: TimelineRecord) => {
  // 从原始交易列表里找到该交易
  const tx = allRawTx.value.find((t) => t.ID === record.recordId)
  if (tx) {
    editingTx.value = tx
    showEditTxModal.value = true
  }
}

const onTxUpdated = async () => {
  await loadAll()
}

const confirmDelete = async (record: TimelineRecord) => {
  if (record.type === 'transaction') {
    if (!confirm(`确定删除这条记录吗？\n课程：${record.courseName}`)) return
    try {
      await deleteTransaction(record.courseId, record.recordId)
      await loadAll()
      toast.success('已删除')
    } catch (e: any) {
      toast.error('删除失败：' + (e.message || '未知错误'))
    }
  } else {
    if (
      !confirm(
        `确定删除这条打卡记录吗？\n课程：${record.courseName}\n日期：${formatDateOnly(record.timestamp)}`,
      )
    )
      return
    try {
      await deleteVisit(record.courseId, record.recordId)
      await loadAll()
      toast.success('已删除')
    } catch (e: any) {
      toast.error('删除失败：' + (e.message || '未知错误'))
    }
  }
}

// 保留原始交易数据（供编辑弹窗使用）
const allRawTx = ref<CourseTransaction[]>([])

// ============ 数据加载 ============

const loadCourses = async () => {
  try {
    courses.value = await listAllCourses()
  } catch (e: any) {
    toast.error('加载课程失败：' + (e.message || '未知错误'))
  }
}

const loadAll = async () => {
  loading.value = true
  try {
    await loadCourses()

    // 建立 courseId → { courseName, childId, childName } 映射
    const courseMap = new Map<number, { courseName: string; childId: number; childName: string }>()
    for (const c of courses.value) {
      courseMap.set(c.ID, {
        courseName: c.CourseName,
        childId: c.ChildUserID,
        childName: c.ChildName || '',
      })
    }

    const records: TimelineRecord[] = []

    // 1. 加载所有课时交易
    const rawTx: CourseTransaction[] = []
    for (const c of courses.value) {
      if (c.CourseType !== 'hourly') continue
      const list = await getTransactions(c.ID).catch(() => [])
      if (list && list.length) {
        rawTx.push(...list)
        const info = courseMap.get(c.ID)
        if (!info) continue
        for (const t of list) {
          records.push({
            id: `tx-${t.ID}`,
            type: 'transaction',
            recordId: t.ID,
            courseId: c.ID,
            courseName: info.courseName,
            childId: info.childId,
            childName: info.childName,
            timestamp: t.TransactionDate,
            transactionType: t.TransactionType,
            changeAmount: t.ChangeAmount,
            paidAmount: t.PaidAmount,
            note: t.Note || '',
          })
        }
      }
    }
    allRawTx.value = rawTx

    // 2. 加载所有周期卡打卡
    for (const c of courses.value) {
      if (c.CourseType !== 'period') continue
      const list = await listVisits(c.ID, 500).catch(() => [])
      if (list && list.length) {
        const info = courseMap.get(c.ID)
        if (!info) continue
        for (const v of list) {
          records.push({
            id: `visit-${v.ID}`,
            type: 'visit',
            recordId: v.ID,
            courseId: c.ID,
            courseName: info.courseName,
            childId: info.childId,
            childName: info.childName,
            timestamp: v.VisitDate,
            sourceType: v.SourceType,
            note: v.Note || '',
          })
        }
      }
    }

    // 3. 按时间倒序
    records.sort((a, b) => new Date(b.timestamp).getTime() - new Date(a.timestamp).getTime())
    timeline.value = records
  } finally {
    loading.value = false
  }
}

const loadChildUsers = async () => {
  try {
    childUsers.value = await listUsers('child')
  } catch (e) {
    console.error('加载孩子失败', e)
  }
}

// 过滤变化时重置选中日期
watch([filterCourse, filterChildId, filterType], () => {
  selectedDate.value = null
})

// ============ 导出 ============

const exportData = () => {
  const data = JSON.stringify(filteredTimeline.value, null, 2)
  const blob = new Blob([data], { type: 'application/json' })
  const url = URL.createObjectURL(blob)
  const a = document.createElement('a')
  a.href = url
  a.download = `records_${new Date().toISOString().split('T')[0]}.json`
  a.click()
  URL.revokeObjectURL(url)
}

// ============ 初始化 ============

onMounted(async () => {
  await Promise.all([loadChildUsers(), loadAll()])
})
</script>
