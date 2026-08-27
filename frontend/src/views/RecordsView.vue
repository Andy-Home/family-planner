<template>
  <div class="bg-white rounded-2xl shadow-md border border-gray-100 p-6">
    <h2 class="text-xl font-bold mb-4 flex items-center gap-2">
      <span>📋</span> 全部记录
      <span class="ml-auto text-sm font-normal text-gray-400">
        <router-link to="/courses" class="text-purple-600 hover:underline">← 返回首页</router-link>
      </span>
    </h2>

    <div class="flex flex-wrap items-center gap-3 mb-4">
      <select v-model="filterCourse" class="w-48 rounded-xl border-gray-200 focus:border-purple-400 focus:ring-2 focus:ring-purple-200 transition p-2 text-sm">
        <option value="all">全部课程</option>
        <option v-for="c in store.courses" :key="c.ID" :value="String(c.ID)">{{ c.CourseName }}</option>
      </select>
      <div class="flex gap-1 bg-gray-100 rounded-xl p-1">
        <button @click="viewMode = 'list'" :class="['px-4 py-1.5 rounded-lg font-medium text-sm', viewMode === 'list' ? 'bg-white shadow text-purple-600' : 'text-gray-500 hover:text-gray-700']">📋 列表</button>
        <button @click="viewMode = 'calendar'" :class="['px-4 py-1.5 rounded-lg font-medium text-sm', viewMode === 'calendar' ? 'bg-white shadow text-purple-600' : 'text-gray-500 hover:text-gray-700']">📅 日历</button>
      </div>
    </div>

    <div v-if="viewMode === 'list'">
      <div v-if="filteredRecords.length === 0" class="text-center py-8 text-gray-400">没有符合条件的记录</div>
      <div v-else class="space-y-4">
        <div v-for="group in groupedRecords" :key="group.courseId" class="border-b border-gray-100 pb-3">
          <div class="font-bold text-purple-700 mb-2">{{ group.courseName }}</div>
          <div class="space-y-2">
            <div v-for="r in group.records" :key="r.ID" class="flex items-center gap-3 p-2 hover:bg-purple-50 rounded-xl transition">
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

    <div v-else>
      <!-- 日历视图（简化版，可扩展） -->
      <div class="text-center py-8 text-gray-400">日历视图待完善，可参考原 HTML 实现</div>
    </div>

    <div class="flex flex-wrap gap-3 mt-6">
      <button @click="exportData" class="py-2 px-4 rounded-xl font-medium transition flex items-center justify-center gap-2 border-2 border-purple-600 text-purple-600 hover:bg-purple-600 hover:text-white">📤 导出数据</button>
      <button @click="clearAll" class="py-2 px-4 rounded-xl font-medium transition flex items-center justify-center gap-2 bg-red-500 text-white hover:bg-red-600 shadow-md">🗑️ 清空全部</button>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'
import { useCourseStore } from '@/stores/course'
import { getTransactions } from '@/api/course'
import type { CourseTransaction } from '@/types/course'

const store = useCourseStore()
const filterCourse = ref('all')
const viewMode = ref<'list' | 'calendar'>('list')
const allRecords = ref<CourseTransaction[]>([])

const filteredRecords = computed(() => {
  if (filterCourse.value === 'all') return allRecords.value
  return allRecords.value.filter(r => r.CourseID === Number(filterCourse.value))
})

const groupedRecords = computed(() => {
  const groups: Record<number, { courseId: number; courseName: string; records: CourseTransaction[] }> = {}
  for (const r of filteredRecords.value) {
    const c = store.courses.find(c => c.ID === r.CourseID)
    const name = c ? c.CourseName : '未知'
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

const formatDate = (dateStr: string) => {
  const d = new Date(dateStr)
  return d.toLocaleDateString('zh-CN') + ' ' + d.toLocaleTimeString('zh-CN', { hour: '2-digit', minute: '2-digit' })
}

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
    // 实际清空需后端支持
    alert('清空功能需后端实现')
  }
}

onMounted(async () => {
  await store.loadCourses('小宝')
  await loadAllRecords()
})
</script>