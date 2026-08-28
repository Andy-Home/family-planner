<template>
  <div class="bg-white rounded-2xl shadow-md border border-gray-100 p-6">
    <h2 class="text-xl font-bold mb-4 flex items-center gap-2">
      <span>📋</span> 全部记录
      <span class="ml-auto text-sm font-normal text-gray-400">
        <router-link to="/courses" class="text-purple-600 hover:underline">← 返回首页</router-link>
      </span>
    </h2>

    <!-- 过滤器和视图切换 -->
    <div class="flex flex-wrap items-center gap-3 mb-4">
      <select v-model="filterCourse" class="w-48 rounded-xl border-gray-200 focus:border-purple-400 focus:ring-2 focus:ring-purple-200 transition p-2 text-sm">
        <option value="all">全部课程</option>
        <option v-for="c in store.courses" :key="c.ID" :value="String(c.ID)">{{ c.CourseName }}</option>
      </select>
      <div class="flex gap-1 bg-gray-100 rounded-xl p-1">
        <button
          @click="viewMode = 'list'"
          :class="['px-4 py-1.5 rounded-lg font-medium text-sm', viewMode === 'list' ? 'bg-white shadow text-purple-600' : 'text-gray-500 hover:text-gray-700']"
        >
          📋 列表
        </button>
        <button
          @click="viewMode = 'calendar'"
          :class="['px-4 py-1.5 rounded-lg font-medium text-sm', viewMode === 'calendar' ? 'bg-white shadow text-purple-600' : 'text-gray-500 hover:text-gray-700']"
        >
          📅 日历
        </button>
      </div>
    </div>

    <!-- 列表视图 -->
    <div v-if="viewMode === 'list'">
      <div v-if="filteredRecords.length === 0" class="text-center py-8 text-gray-400">没有符合条件的记录</div>
      <div v-else class="space-y-4">
        <div v-for="group in groupedRecords" :key="group.courseId" class="border-b border-gray-100 pb-3">
          <div class="font-bold text-purple-700 mb-2">{{ group.courseName }}</div>
          <div class="space-y-2">
            <div
              v-for="r in group.records"
              :key="r.ID"
              class="flex items-center gap-3 p-2 hover:bg-purple-50 rounded-xl transition"
            >
              <span class="text-xl">{{ r.TransactionType === 'add' || r.TransactionType === 'gift' ? '💰' : '📝' }}</span>
              <div class="flex-1">
                <div class="text-sm">{{ r.TransactionType === 'add' ? '购买' : r.TransactionType === 'gift' ? '赠送' : '消耗' }}</div>
                <div class="text-xs text-gray-400">{{ formatDate(r.TransactionDate) }}</div>
              </div>
              <span :class="r.ChangeAmount > 0 ? 'text-green-600' : 'text-red-500'" class="font-bold">
                {{ r.ChangeAmount > 0 ? '+' : '' }}{{ r.ChangeAmount }}
              </span>
            </div>
          </div>
        </div>
      </div>
    </div>

    <!-- 日历视图 -->
    <div v-else>
      <!-- 月份切换 -->
      <div class="flex items-center justify-between mb-4">
        <button @click="prevMonth" class="p-2 rounded-full hover:bg-gray-100 transition">◀</button>
        <span class="text-lg font-semibold">{{ currentYear }}年{{ currentMonth + 1 }}月</span>
        <button @click="nextMonth" class="p-2 rounded-full hover:bg-gray-100 transition">▶</button>
      </div>

      <!-- 日历网格 -->
      <div class="grid grid-cols-7 gap-1 mb-2">
        <div v-for="day in weekDays" :key="day" class="text-center text-sm font-medium text-gray-500 py-1">
          {{ day }}
        </div>
      </div>
      <div class="grid grid-cols-7 gap-1">
        <div
          v-for="day in calendarDays"
          :key="day.key"
          class="min-h-[60px] p-1 border border-gray-100 rounded-lg bg-gray-50/50 hover:bg-gray-100 transition cursor-pointer"
          :class="{
            'bg-purple-50 border-purple-300': day.isToday,
            'bg-purple-100 border-purple-400': day.isSelected,
            'opacity-40': !day.isCurrentMonth,
          }"
          @click="selectDate(day.date)"
        >
          <div class="text-xs font-medium">{{ day.day }}</div>
          <div class="mt-1 flex flex-wrap gap-0.5">
            <span
              v-for="(tag, idx) in day.tags"
              :key="idx"
              class="inline-block text-[10px] font-bold px-1.5 py-0.5 rounded-full"
              :style="{
                backgroundColor: tag.color + '20',
                color: tag.color,
              }"
            >
              {{ tag.label }}
            </span>
          </div>
        </div>
      </div>

      <!-- 选中日期的详情 -->
      <div v-if="selectedDateRecords.length > 0" class="mt-4 p-3 bg-purple-50 rounded-xl border border-purple-200">
        <div class="font-semibold text-sm text-purple-800 mb-2">
          📅 {{ selectedDateStr }} 的记录
        </div>
        <div class="space-y-2 max-h-60 overflow-y-auto">
          <div
            v-for="r in selectedDateRecords"
            :key="r.ID"
            class="flex items-center gap-3 p-2 bg-white rounded-lg shadow-sm"
          >
            <span class="text-lg">{{ r.TransactionType === 'add' || r.TransactionType === 'gift' ? '💰' : '📝' }}</span>
            <div class="flex-1 text-sm">
              <span class="font-medium">{{ getCourseName(r.CourseID) }}</span>
              <span class="text-gray-500 ml-2">{{ r.TransactionType === 'add' ? '购买' : r.TransactionType === 'gift' ? '赠送' : '消耗' }}</span>
              <span v-if="r.Note" class="text-gray-400 ml-2 text-xs">— {{ r.Note }}</span>
            </div>
            <span :class="r.ChangeAmount > 0 ? 'text-green-600' : 'text-red-500'" class="font-bold">
              {{ r.ChangeAmount > 0 ? '+' : '' }}{{ r.ChangeAmount }}
            </span>
          </div>
        </div>
      </div>
      <div v-else-if="selectedDate" class="mt-4 text-center text-gray-400 text-sm">当天没有记录</div>
    </div>

    <!-- 操作按钮 -->
    <div class="flex flex-wrap gap-3 mt-6">
      <button @click="exportData" class="py-2 px-4 rounded-xl font-medium transition flex items-center justify-center gap-2 border-2 border-purple-600 text-purple-600 hover:bg-purple-600 hover:text-white">📤 导出数据</button>
      <button @click="clearAll" class="py-2 px-4 rounded-xl font-medium transition flex items-center justify-center gap-2 bg-red-500 text-white hover:bg-red-600 shadow-md">🗑️ 清空全部</button>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted, watch } from 'vue'
import { useCourseStore } from '@/stores/course'
import { getTransactions } from '@/api/course'
import type { CourseTransaction } from '@/types/course'

const store = useCourseStore()
const filterCourse = ref('all')
const viewMode = ref<'list' | 'calendar'>('list')
const allRecords = ref<CourseTransaction[]>([])

// 日历状态
const currentYear = ref(new Date().getFullYear())
const currentMonth = ref(new Date().getMonth())
const selectedDate = ref<Date | null>(null)

// 星期几
const weekDays = ['日', '一', '二', '三', '四', '五', '六']

// 获取课程名称
const getCourseName = (id: number) => {
  const c = store.courses.find(c => c.ID === id)
  return c ? c.CourseName : '未知'
}

// 格式化日期
const formatDate = (dateStr: string) => {
  const d = new Date(dateStr)
  return d.toLocaleDateString('zh-CN') + ' ' + d.toLocaleTimeString('zh-CN', { hour: '2-digit', minute: '2-digit' })
}

// 过滤记录
const filteredRecords = computed(() => {
  if (filterCourse.value === 'all') return allRecords.value
  return allRecords.value.filter(r => r.CourseID === Number(filterCourse.value))
})

// 分组（列表视图）
const groupedRecords = computed(() => {
  const groups: Record<number, { courseId: number; courseName: string; records: CourseTransaction[] }> = {}
  for (const r of filteredRecords.value) {
    const name = getCourseName(r.CourseID)
    if (!groups[r.CourseID]) {
      groups[r.CourseID] = { courseId: r.CourseID, courseName: name, records: [] }
    }
    groups[r.CourseID].records.push(r)
  }
  return Object.values(groups).sort((a, b) => {
    const aTime = a.records[0]?.TransactionDate || ''
    const bTime = b.records[0]?.TransactionDate || ''
    return new Date(bTime).getTime() - new Date(aTime).getTime()
  })
})

// ========== 日历逻辑 ==========
// 生成日历天数
const calendarDays = computed(() => {
  const year = currentYear.value
  const month = currentMonth.value
  const firstDay = new Date(year, month, 1).getDay()
  const daysInMonth = new Date(year, month + 1, 0).getDate()
  const today = new Date()
  const todayDate = today.getDate()
  const todayMonth = today.getMonth()
  const todayYear = today.getFullYear()

  const days = []
  const recordsByDate: Record<string, CourseTransaction[]> = {}

  // 按日期分组记录（只取当前月）
  for (const r of filteredRecords.value) {
    const d = new Date(r.TransactionDate)
    if (d.getFullYear() === year && d.getMonth() === month) {
      const key = d.getDate()
      if (!recordsByDate[key]) recordsByDate[key] = []
      recordsByDate[key].push(r)
    }
  }

  // 上月剩余天数
  const prevMonthDays = new Date(year, month, 0).getDate()
  for (let i = firstDay - 1; i >= 0; i--) {
    const day = prevMonthDays - i
    const date = new Date(year, month - 1, day)
    days.push({
      key: `prev-${day}`,
      day,
      date,
      isCurrentMonth: false,
      isToday: false,
      isSelected: false,
      tags: [],
    })
  }

  // 本月天数
  for (let d = 1; d <= daysInMonth; d++) {
    const date = new Date(year, month, d)
    const isToday = d === todayDate && month === todayMonth && year === todayYear
    const isSelected = selectedDate.value && selectedDate.value.getDate() === d &&
                       selectedDate.value.getMonth() === month &&
                       selectedDate.value.getFullYear() === year
    const records = recordsByDate[d] || []
    // 生成标签：每个课程显示一个颜色标记
    const courseTags: { label: string; color: string }[] = []
    const courseStats: Record<number, { purchase: number; consume: number }> = {}
    for (const r of records) {
      const cid = r.CourseID
      if (!courseStats[cid]) {
        courseStats[cid] = { purchase: 0, consume: 0 }
      }
      if (r.ChangeAmount > 0) {
        courseStats[cid].purchase += r.ChangeAmount
      } else {
        courseStats[cid].consume += Math.abs(r.ChangeAmount)
      }
    }
    // 为每个课程生成一个标签
    const courseColors = ['#6c5ce7', '#00b894', '#e17055', '#fdcb6e', '#0984e3']
    let colorIdx = 0
    for (const cid in courseStats) {
      const stat = courseStats[cid]
      const labels = []
      if (stat.purchase > 0) labels.push(`+${stat.purchase}`)
      if (stat.consume > 0) labels.push(`-${stat.consume}`)
      if (labels.length > 0) {
        const color = courseColors[colorIdx % courseColors.length]
        courseTags.push({
          label: labels.join('/'),
          color: color,
        })
        colorIdx++
      }
    }

    days.push({
      key: `${year}-${month}-${d}`,
      day: d,
      date,
      isCurrentMonth: true,
      isToday,
      isSelected,
      tags: courseTags.slice(0, 3), // 最多显示3个标签
    })
  }

  // 补全下月开头
  const totalCells = days.length
  const remaining = (7 - (totalCells % 7)) % 7
  for (let i = 1; i <= remaining; i++) {
    const date = new Date(year, month + 1, i)
    days.push({
      key: `next-${i}`,
      day: i,
      date,
      isCurrentMonth: false,
      isToday: false,
      isSelected: false,
      tags: [],
    })
  }

  return days
})

// 选中日期记录
const selectedDateRecords = computed(() => {
  if (!selectedDate.value) return []
  const year = selectedDate.value.getFullYear()
  const month = selectedDate.value.getMonth()
  const day = selectedDate.value.getDate()
  return filteredRecords.value.filter(r => {
    const d = new Date(r.TransactionDate)
    return d.getFullYear() === year && d.getMonth() === month && d.getDate() === day
  }).sort((a, b) => new Date(b.TransactionDate).getTime() - new Date(a.TransactionDate).getTime())
})

const selectedDateStr = computed(() => {
  if (!selectedDate.value) return ''
  const d = selectedDate.value
  return `${d.getFullYear()}年${d.getMonth()+1}月${d.getDate()}日`
})

// 切换月份
const prevMonth = () => {
  if (currentMonth.value === 0) {
    currentMonth.value = 11
    currentYear.value--
  } else {
    currentMonth.value--
  }
  // 清除选中日期
  selectedDate.value = null
}

const nextMonth = () => {
  if (currentMonth.value === 11) {
    currentMonth.value = 0
    currentYear.value++
  } else {
    currentMonth.value++
  }
  selectedDate.value = null
}

// 选择日期
const selectDate = (date: Date) => {
  selectedDate.value = date
}

// ========== 数据加载 ==========
const loadAllRecords = async () => {
  const all: CourseTransaction[] = []
  for (const c of store.courses) {
    const res = await getTransactions(c.ID).catch(() => [])
    if (res && res.length) {
      all.push(...res)
    }
  }
  all.sort((a, b) => new Date(b.TransactionDate).getTime() - new Date(a.TransactionDate).getTime())
  allRecords.value = all
}

// 监听筛选变化时重置选中日期
watch(filterCourse, () => {
  selectedDate.value = null
  // 重新加载数据（如果课程改变，可能需要重新拉取，但这里我们已有全部记录，只需重新过滤）
  // 注意：如果筛选改变，日历中显示的记录会动态变化
})

// ========== 导出 & 清空 ==========
const exportData = () => {
  const data = JSON.stringify(allRecords.value, null, 2)
  const blob = new Blob([data], { type: 'application/json' })
  const url = URL.createObjectURL(blob)
  const a = document.createElement('a')
  a.href = url
  a.download = `records_${new Date().toISOString().split('T')[0]}.json`
  a.click()
  URL.revokeObjectURL(url)
}

const clearAll = () => {
  if (confirm('确定清空所有记录吗？')) {
    alert('清空功能需后端实现')
  }
}

// ========== 生命周期 ==========
onMounted(async () => {
  await loadAllRecords()
})
</script>