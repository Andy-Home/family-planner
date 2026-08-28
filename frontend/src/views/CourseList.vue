<template>
  <div>
    <!-- 统计卡片 -->
    <div class="grid grid-cols-2 md:grid-cols-4 gap-4 mb-6">
      <StatCard label="📚 课程数量" :value="stats.totalCourses" color="purple" />
      <StatCard label="✅ 总剩余课时" :value="stats.totalRemaining" color="green" />
      <StatCard label="📝 已消耗课时" :value="stats.totalConsumed" color="blue" />
      <StatCard label="💰 总花费" :value="formatPrice(stats.totalSpent)" color="red" />
    </div>

    <!-- 主区域：课程列表 + 侧边栏 -->
    <div class="grid grid-cols-1 lg:grid-cols-3 gap-6">
      <!-- 课程列表 -->
      <div class="lg:col-span-2">
        <div class="bg-white rounded-2xl shadow-md border border-gray-100 p-4 sm:p-6">
          <h2 class="text-lg font-bold mb-4 flex items-center gap-2">
            <span>📖</span> 我的课程
          </h2>
          <div v-if="store.courses.length === 0" class="text-center py-12 text-gray-400">
            <div class="text-4xl mb-2">📚</div>
            <p>还没有添加课程，点击右上角「添加课程」开始吧！</p>
          </div>
          <div v-else class="space-y-4">
            <CourseCard
              v-for="course in store.courses"
              :key="course.ID"
              :course="course"
              @click="goToDetail(course.ID)"
              @delete="confirmDeleteCourse(course.ID)"
            />
          </div>
        </div>
      </div>

      <!-- 右侧边栏 -->
      <div class="space-y-6">
        <!-- 快捷操作 -->
        <div class="bg-white rounded-2xl shadow-md border border-gray-100 p-5">
          <h3 class="font-bold mb-3 flex items-center gap-2"><span>⚡</span> 快捷操作</h3>
          <div class="space-y-2">
            <button
              @click="openPurchase"
              class="w-full py-2.5 px-4 rounded-xl font-medium transition flex items-center justify-center gap-2 bg-purple-600 text-white hover:bg-purple-700 shadow-md"
            >
              💰 购买 / 新增课时
            </button>
            <button
              @click="openConsume"
              class="w-full py-2.5 px-4 rounded-xl font-medium transition flex items-center justify-center gap-2 bg-red-500 text-white hover:bg-red-600 shadow-md"
            >
              📝 记录上课（消耗课时）
            </button>
            <router-link
              to="/records"
              class="w-full py-2.5 px-4 rounded-xl font-medium transition flex items-center justify-center gap-2 border-2 border-purple-600 text-purple-600 hover:bg-purple-600 hover:text-white block text-center"
            >
              📋 查看全部记录
            </router-link>
          </div>
        </div>

        <!-- 最近记录 -->
        <div class="bg-white rounded-2xl shadow-md border border-gray-100 p-5">
          <h3 class="font-bold mb-3 flex items-center gap-2"><span>🕐</span> 最近记录</h3>
          <div v-if="recentRecords.length === 0" class="text-center text-gray-400 py-4 text-sm">
            暂无记录
          </div>
          <div v-else class="space-y-2 max-h-64 overflow-y-auto pr-1">
            <div
              v-for="record in recentRecords"
              :key="record.ID"
              class="flex items-center gap-3 p-2 rounded-xl hover:bg-purple-50 transition border border-gray-100"
            >
              <span class="text-xl">{{ record.TransactionType === 'add' || record.TransactionType === 'gift' ? '💰' : '📝' }}</span>
              <div class="flex-1 min-w-0">
                <div class="text-sm font-medium truncate">{{ getCourseName(record.CourseID) }}</div>
                <div class="text-xs text-gray-400">{{ formatDate(record.TransactionDate) }}</div>
              </div>
              <span :class="record.ChangeAmount > 0 ? 'text-green-600' : 'text-red-500'" class="font-bold">
                {{ record.ChangeAmount > 0 ? '+' : '' }}{{ record.ChangeAmount }}
              </span>
            </div>
          </div>
        </div>
      </div>
    </div>

    <!-- 弹窗（购买、消耗） -->
    <Modal v-model="showPurchaseModal" title="💰 购买 / 新增课时" @confirm="handlePurchase">
      <div class="space-y-3">
        <div>
          <label class="block text-sm font-medium text-gray-700">选择课程</label>
          <select v-model="purchaseForm.courseId" class="w-full rounded-xl border-gray-200 focus:border-purple-400 focus:ring-2 focus:ring-purple-200 transition p-2.5 text-sm">
            <option v-for="c in store.courses" :key="c.ID" :value="String(c.ID)">
              {{ c.CourseName }} (剩余{{ getRemaining(c.ID) }}节)
            </option>
          </select>
        </div>
        <div class="grid grid-cols-2 gap-3">
          <div>
            <label class="block text-sm font-medium text-gray-700">课时数</label>
            <input v-model.number="purchaseForm.count" type="number" min="1" class="w-full rounded-xl border-gray-200 focus:border-purple-400 focus:ring-2 focus:ring-purple-200 transition p-2.5 text-sm" />
          </div>
          <div>
            <label class="block text-sm font-medium text-gray-700">总价 (元)</label>
            <input v-model.number="purchaseForm.price" type="number" min="0" step="0.01" class="w-full rounded-xl border-gray-200 focus:border-purple-400 focus:ring-2 focus:ring-purple-200 transition p-2.5 text-sm" />
          </div>
        </div>
        <div>
          <label class="block text-sm font-medium text-gray-700">备注</label>
          <input v-model="purchaseForm.note" type="text" class="w-full rounded-xl border-gray-200 focus:border-purple-400 focus:ring-2 focus:ring-purple-200 transition p-2.5 text-sm" placeholder="例如：双十一优惠" />
        </div>
      </div>
    </Modal>

    <Modal v-model="showConsumeModal" title="📝 记录上课" @confirm="handleConsume">
      <div class="space-y-3">
        <div>
          <label class="block text-sm font-medium text-gray-700">选择课程</label>
          <select v-model="consumeForm.courseId" class="w-full rounded-xl border-gray-200 focus:border-purple-400 focus:ring-2 focus:ring-purple-200 transition p-2.5 text-sm">
            <option v-for="c in store.courses" :key="c.ID" :value="String(c.ID)" :disabled="getRemaining(c.ID) <= 0">
              {{ c.CourseName }} (剩余{{ getRemaining(c.ID) }}节)
            </option>
          </select>
        </div>
        <div>
          <label class="block text-sm font-medium text-gray-700">消耗课时数</label>
          <input v-model.number="consumeForm.count" type="number" min="1" class="w-full rounded-xl border-gray-200 focus:border-purple-400 focus:ring-2 focus:ring-purple-200 transition p-2.5 text-sm" />
        </div>
        <div>
          <label class="block text-sm font-medium text-gray-700">上课日期</label>
          <input v-model="consumeForm.date" type="date" class="w-full rounded-xl border-gray-200 focus:border-purple-400 focus:ring-2 focus:ring-purple-200 transition p-2.5 text-sm" />
        </div>
        <div>
          <label class="block text-sm font-medium text-gray-700">备注</label>
          <input v-model="consumeForm.note" type="text" class="w-full rounded-xl border-gray-200 focus:border-purple-400 focus:ring-2 focus:ring-purple-200 transition p-2.5 text-sm" placeholder="例如：第3单元" />
        </div>
      </div>
    </Modal>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted, watch } from 'vue'
import { useRouter } from 'vue-router'
import { useAppStore } from '@/stores/app'
import { useCourseStore } from '@/stores/course'
import { consumeHours, addHours, getTransactions, deleteCourse } from '@/api/course'
import CourseCard from '@/components/CourseCard.vue'
import StatCard from '@/components/StatCard.vue'
import Modal from '@/components/Modal.vue'
import type { CourseTransaction } from '@/types/course'

const router = useRouter()
const appStore = useAppStore()
const store = useCourseStore()

const stats = computed(() => {
  const totalRemaining = store.courses.reduce((sum, c) => sum + (c.RemainingHours || 0), 0)
  const totalConsumed = store.courses.reduce((sum, c) => sum + ((c.TotalHours || 0) - (c.RemainingHours || 0)), 0)
  const totalSpent = store.courses.reduce((sum, c) => sum + (c.TotalPrice || 0), 0)
  return {
    totalCourses: store.courses.length,
    totalRemaining,
    totalConsumed,
    totalSpent,
  }
})

const recentRecords = ref<CourseTransaction[]>([])
const loadRecentRecords = async () => {
  const allRecords: CourseTransaction[] = []
  for (const c of store.courses) {
    const res = await getTransactions(c.ID).catch(() => [])
    if (res && res.length) {
      allRecords.push(...res)
    }
  }
  allRecords.sort((a, b) => new Date(b.TransactionDate).getTime() - new Date(a.TransactionDate).getTime())
  recentRecords.value = allRecords.slice(0, 5)
}

const getCourseName = (id: number) => {
  const c = store.courses.find(c => c.ID === id)
  return c ? c.CourseName : '未知'
}
const getRemaining = (id: number) => {
  const c = store.courses.find(c => c.ID === id)
  return c ? c.RemainingHours : 0
}
const formatPrice = (val: number) => '¥' + (val || 0).toFixed(0)
const formatDate = (dateStr: string) => {
  const d = new Date(dateStr)
  return d.toLocaleDateString('zh-CN') + ' ' + d.toLocaleTimeString('zh-CN', { hour: '2-digit', minute: '2-digit' })
}

const goToDetail = (id: number) => router.push(`/courses/${id}`)
const confirmDeleteCourse = (id: number) => {
    const course = store.courses.find(c => c.ID === id)
    if (!course) return
    if (confirm(
        `⚠️ 确定要删除课程「${course.CourseName}」吗？\n` +
        `剩余课时：${course.RemainingHours} 节\n` +
        `总花费：¥${course.TotalPrice || 0}\n\n` +
        `删除后可在“回收站”中恢复，30天后自动清理。`
    )) {
        deleteCourseHandler(id)
    }
}

const deleteCourseHandler = async (id: number) => {
    try {
        await deleteCourse(id)
        alert('课程已删除') // 或使用 Toast
        // 刷新当前孩子的课程列表
        await store.loadCourses(appStore.currentChild?.Name || '')
        // 刷新最近记录
        await loadRecentRecords()
    } catch (error: any) {
        alert('删除失败：' + (error.message || '未知错误'))
    }
}

// 购买弹窗
const showPurchaseModal = ref(false)
const purchaseForm = ref({ courseId: '', count: 1, price: 0, note: '' })
const openPurchase = () => {
  if (store.courses.length === 0) {
    alert('请先添加课程')
    return
  }
  purchaseForm.value.courseId = String(store.courses[0].ID)
  showPurchaseModal.value = true
}
const handlePurchase = async () => {
  const { courseId, count, price, note } = purchaseForm.value
  const id = Number(courseId)
  if (!id || count < 1) { alert('请填写正确信息'); return }
  await addHours(id, count, 'add', price, note)
  await loadRecentRecords()
  showPurchaseModal.value = false
}

// 消耗弹窗
const showConsumeModal = ref(false)
const consumeForm = ref({ courseId: '', count: 1, date: '', note: '' })
const openConsume = () => {
  if (store.courses.length === 0) {
    alert('请先添加课程')
    return
  }
  const first = store.courses[0]
  consumeForm.value.courseId = String(first.ID)
  const today = new Date().toISOString().split('T')[0]
  consumeForm.value.date = today
  showConsumeModal.value = true
}
const handleConsume = async () => {
  const { courseId, count, date, note } = consumeForm.value
  const id = Number(courseId)
  if (!id || count < 1 || !date) { alert('请填写完整信息'); return }
  await consumeHours(id, count, note, date)
  await loadRecentRecords()
  showConsumeModal.value = false
}

const childName = computed(() => appStore.currentChild?.Name || '')
// 加载课程
const loadCourses = async () => {
  if (childName.value) {
    await store.loadCourses(childName.value)
  } else {
    store.courses = []
  }
}

watch(() => appStore.currentChild, () => {
  loadCourses()
}, { immediate: true })

onMounted(async () => {
  await loadRecentRecords()
})
</script>