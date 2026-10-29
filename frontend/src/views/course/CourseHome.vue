<template>
  <div class="w-full max-w-7xl mx-auto space-y-4">
    <!-- 面包屑 -->
    <div class="flex items-center gap-2 text-sm text-gray-500">
      <router-link
        to="/"
        class="hover:text-purple-600"
      >
        🏠 首页
      </router-link>
      <span>/</span>
      <span class="text-gray-700 font-medium">📚 课时管理</span>
    </div>

    <div class="grid grid-cols-1 lg:grid-cols-3 gap-6">
      <!-- 左侧：课程列表 -->
      <div class="lg:col-span-2 space-y-4">
        <div class="bg-white rounded-2xl shadow-md border border-gray-100 p-4">
          <h2 class="font-bold text-gray-800 mb-3">
            课程列表
          </h2>

          <!-- 过滤栏 -->
          <div class="flex flex-wrap gap-3 mb-4">
            <select
              v-model="filterChildId"
              class="rounded-xl border-gray-200 text-sm p-2 focus:border-purple-400 focus:ring-2 focus:ring-purple-200"
            >
              <option :value="0">
                全部孩子
              </option>
              <option
                v-for="c in childUsers"
                :key="c.ID"
                :value="c.ID"
              >
                {{ c.DisplayName }}
              </option>
            </select>

            <select
              v-model="filterRemaining"
              class="rounded-xl border-gray-200 text-sm p-2 focus:border-purple-400 focus:ring-2 focus:ring-purple-200"
            >
              <option value="all">
                全部课时
              </option>
              <option value="sufficient">
                剩余充足
              </option>
              <option value="low">
                剩余不足
              </option>
              <option value="empty">
                已用完
              </option>
            </select>

            <select
              v-model="filterType"
              class="rounded-xl border-gray-200 text-sm p-2 focus:border-purple-400 focus:ring-2 focus:ring-purple-200"
            >
              <option value="all">
                全部类型
              </option>
              <option value="hourly">
                课时卡
              </option>
              <option value="period">
                周期卡
              </option>
            </select>
          </div>

          <!-- 加载中 -->
          <div
            v-if="loading"
            class="space-y-3"
          >
            <div
              v-for="i in 2"
              :key="i"
              class="animate-pulse border rounded-xl p-4"
            >
              <div class="h-5 bg-gray-200 rounded w-1/3 mb-3" />
              <div class="h-3 bg-gray-100 rounded w-2/3" />
            </div>
          </div>

          <!-- 空 -->
          <div
            v-else-if="courses.length === 0"
            class="text-center py-12 text-gray-400"
          >
            <div class="text-4xl mb-2">
              📚
            </div>
            <div class="text-sm">
              还没有课程
            </div>
          </div>

          <!-- 课程卡片 -->
          <div
            v-else
            class="space-y-3"
          >
            <CourseCard
              v-for="course in courses"
              :key="course.ID"
              :course="course"
              @click="goDetail(course.ID)"
              @delete="confirmDeleteCourse(course.ID)"
            />
          </div>
        </div>
      </div>

      <!-- 右侧：快捷操作 + 最近记录 -->
      <div class="space-y-4">
        <!-- 快捷操作 -->
        <div class="bg-white rounded-2xl shadow-md border border-gray-100 p-5">
          <h3 class="font-bold mb-3 flex items-center gap-2">
            ⚡ 快捷操作
          </h3>
          <div class="space-y-2">
            <button
              class="w-full py-2.5 px-4 rounded-xl font-medium transition flex items-center justify-center gap-2 bg-purple-600 text-white hover:bg-purple-700 shadow-md"
              @click="openPurchase"
            >
              💰 购买 / 新增课时
            </button>
            <button
              class="w-full py-2.5 px-4 rounded-xl font-medium transition flex items-center justify-center gap-2 bg-red-500 text-white hover:bg-red-600 shadow-md"
              @click="openConsume"
            >
              📝 记录上课（消耗课时）
            </button>
            <router-link
              to="/records"
              class="w-full py-2.5 px-4 rounded-xl font-medium transition flex items-center justify-center gap-2 border-2 border-purple-600 text-purple-600 hover:bg-purple-600 hover:text-white text-center"
            >
              📋 查看全部记录
            </router-link>
            <button
              class="w-full py-2.5 px-4 rounded-xl font-medium transition flex items-center justify-center gap-2 border-2 border-gray-200 text-gray-600 hover:border-purple-300 hover:text-purple-600"
              @click="router.push('/courses/add')"
            >
              ➕ 添加课程
            </button>
          </div>
        </div>

        <!-- 最近记录 -->
        <div class="bg-white rounded-2xl shadow-md border border-gray-100 p-5">
          <h3 class="font-bold mb-3 flex items-center gap-2">
            🕐 最近记录
          </h3>
          <div
            v-if="recentRecords.length === 0"
            class="text-center text-gray-400 py-4 text-sm"
          >
            暂无记录
          </div>
          <div
            v-else
            class="space-y-2 max-h-72 overflow-y-auto pr-1"
          >
            <div
              v-for="r in recentRecords"
              :key="r.ID"
              class="flex items-center gap-3 p-2 rounded-xl hover:bg-purple-50 transition border border-gray-100"
            >
              <span class="text-lg">
                {{ r.ChangeAmount > 0 ? '💰' : '📝' }}
              </span>
              <div class="flex-1 min-w-0">
                <div class="text-sm font-medium truncate">
                  {{ getCourseNameById(r.CourseID) }}
                </div>
                <div class="text-xs text-gray-400">
                  {{ formatDateOnly(r.TransactionDate) }}
                </div>
              </div>
              <span
                :class="r.ChangeAmount > 0 ? 'text-green-600' : 'text-red-500'"
                class="font-bold text-sm"
              >
                {{ r.ChangeAmount > 0 ? '+' : '' }}{{ r.ChangeAmount }}
              </span>
            </div>
          </div>
        </div>
      </div>
    </div>

    <!-- 购买弹窗 -->
    <Modal
      v-model="showPurchaseModal"
      title="💰 购买 / 新增课时"
      @confirm="handlePurchase"
    >
      <div class="space-y-3">
        <div>
          <label class="block text-sm font-medium text-gray-700">选择课程</label>
          <select
            v-model="purchaseForm.courseId"
            class="w-full rounded-xl border-gray-200 p-2.5 text-sm"
          >
            <option
              v-for="c in courses"
              :key="c.ID"
              :value="String(c.ID)"
            >
              {{ c.CourseName }} · {{ c.ChildName }}（剩余 {{ c.RemainingHours }}）
            </option>
          </select>
        </div>
        <div class="grid grid-cols-2 gap-3">
          <div>
            <label class="block text-sm font-medium text-gray-700">课时数</label>
            <input
              v-model.number="purchaseForm.count"
              type="number"
              min="1"
              class="w-full rounded-xl border-gray-200 p-2.5 text-sm"
            >
          </div>
          <div>
            <label class="block text-sm font-medium text-gray-700">总价 (元)</label>
            <input
              v-model.number="purchaseForm.price"
              type="number"
              min="0"
              step="0.01"
              class="w-full rounded-xl border-gray-200 p-2.5 text-sm"
            >
          </div>
        </div>
        <div>
          <label class="block text-sm font-medium text-gray-700">备注</label>
          <input
            v-model="purchaseForm.note"
            type="text"
            class="w-full rounded-xl border-gray-200 p-2.5 text-sm"
          >
        </div>
      </div>
    </Modal>

    <!-- 消耗弹窗 -->
    <Modal
      v-model="showConsumeModal"
      title="📝 记录上课"
      @confirm="handleConsume"
    >
      <div class="space-y-3">
        <div>
          <label class="block text-sm font-medium text-gray-700">选择课程</label>
          <select
            v-model="consumeForm.courseId"
            class="w-full rounded-xl border-gray-200 p-2.5 text-sm"
          >
            <option
              v-for="c in courses"
              :key="c.ID"
              :value="String(c.ID)"
              :disabled="c.RemainingHours <= 0"
            >
              {{ c.CourseName }} · {{ c.ChildName }}（剩余 {{ c.RemainingHours }}）
            </option>
          </select>
        </div>
        <div>
          <label class="block text-sm font-medium text-gray-700">消耗课时数</label>
          <input
            v-model.number="consumeForm.count"
            type="number"
            min="1"
            class="w-full rounded-xl border-gray-200 p-2.5 text-sm"
          >
        </div>
        <div>
          <label class="block text-sm font-medium text-gray-700">上课日期</label>
          <DatePicker v-model="consumeForm.date" />
        </div>
        <div>
          <label class="block text-sm font-medium text-gray-700">备注</label>
          <input
            v-model="consumeForm.note"
            type="text"
            class="w-full rounded-xl border-gray-200 p-2.5 text-sm"
          >
        </div>
      </div>
    </Modal>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted, watch } from 'vue'
import { useRouter } from 'vue-router'
import { toast } from '@/composables/useToast'
import { getCourses, consumeHours, addHours, getTransactions, deleteCourse } from '@/api/course'
import { listUsers, type User } from '@/api/auth'
import CourseCard from '@/views/course/components/CourseCard.vue'
import Modal from '@/components/ui/Modal.vue'
import DatePicker from '@/components/ui/DatePicker.vue'
import type { Course, CourseTransaction, CourseType } from '@/api/course'
import { formatDateOnly } from '@/utils/date'

const router = useRouter()

const courses = ref<Course[]>([])
const childUsers = ref<User[]>([])
const recentRecords = ref<CourseTransaction[]>([])
const loading = ref(false)

const filterChildId = ref(0)
type RemainingFilter = 'all' | 'sufficient' | 'low' | 'empty'
const filterRemaining = ref<RemainingFilter>('all')
const filterType = ref<'all' | CourseType>('all')

// ============ 加载 ============

async function loadCourses() {
  loading.value = true
  try {
    // 'all' 是前端占位值，转 undefined；合法值收窄为 CourseType
    const typeParam: CourseType | undefined =
      filterType.value === 'hourly' || filterType.value === 'period' ? filterType.value : undefined

    const remainingParam = filterRemaining.value === 'all' ? undefined : filterRemaining.value

    courses.value = await getCourses(filterChildId.value || undefined, remainingParam, typeParam)
  } catch (e: any) {
    toast.error('加载失败：' + (e.message || '未知错误'))
  } finally {
    loading.value = false
  }
}

async function loadChildUsers() {
  try {
    childUsers.value = await listUsers('child')
  } catch (e) {
    console.error(e)
  }
}

async function loadRecentRecords() {
  if (courses.value.length === 0) {
    recentRecords.value = []
    return
  }

  try {
    // 并发请求所有课程的交易记录，如果某个失败则返回空数组
    const results = await Promise.all(
      courses.value.map((c) => getTransactions(c.ID).catch(() => [])),
    )
    const all = results.flat()

    // 按时间倒序
    all.sort(
      (a, b) => new Date(b.TransactionDate).getTime() - new Date(a.TransactionDate).getTime(),
    )
    recentRecords.value = all.slice(0, 10)
  } catch (e) {
    console.error('加载最近记录失败', e)
  }
}

// ============ 过滤变化 ============

watch([filterChildId, filterRemaining, filterType], () => {
  loadCourses()
})

// ============ 导航 ============

function goDetail(id: number) {
  router.push(`/courses/${id}`)
}

// ============ 购买 / 消耗 ============

const showPurchaseModal = ref(false)
const purchaseForm = ref({ courseId: '', count: 1, price: 0, note: '' })

function openPurchase() {
  if (courses.value.length === 0) {
    toast.warning('请先添加课程')
    return
  }
  purchaseForm.value.courseId = String(courses.value[0].ID)
  showPurchaseModal.value = true
}

async function handlePurchase() {
  const { courseId, count, price, note } = purchaseForm.value
  const id = Number(courseId)
  if (!id || count < 1) {
    toast.warning('请填写正确信息')
    return
  }
  try {
    await addHours(id, {
      AddAmount: count,
      TransType: 'add',
      PaidAmount: price,
      Note: note,
    })
    toast.success('已增加课时')
    showPurchaseModal.value = false
    await loadCourses()
    await loadRecentRecords()
  } catch (e: any) {
    toast.error('操作失败：' + (e.message || '未知错误'))
  }
}

const showConsumeModal = ref(false)
const consumeForm = ref({ courseId: '', count: 1, date: '', note: '' })

function openConsume() {
  if (courses.value.length === 0) {
    toast.warning('请先添加课程')
    return
  }
  const first = courses.value[0]
  consumeForm.value.courseId = String(first.ID)
  const today = new Date()
  const y = today.getFullYear()
  const m = String(today.getMonth() + 1).padStart(2, '0')
  const d = String(today.getDate()).padStart(2, '0')
  consumeForm.value.date = `${y}-${m}-${d}`
  showConsumeModal.value = true
}

async function handleConsume() {
  const { courseId, count, date, note } = consumeForm.value
  const id = Number(courseId)
  if (!id || count < 1 || !date) {
    toast.warning('请填写完整信息')
    return
  }
  try {
    await consumeHours(id, {
      ConsumeAmount: count,
      Note: note,
      TransactionDate: date,
    })
    toast.success('已消耗课时')
    showConsumeModal.value = false
    await loadCourses()
    await loadRecentRecords()
  } catch (e: any) {
    toast.error('操作失败：' + (e.message || '未知错误'))
  }
}

// ============ 删除 ============

async function confirmDeleteCourse(id: number) {
  const course = courses.value.find((c) => c.ID === id)
  if (!course) return
  if (!confirm(`确定删除课程「${course.CourseName}」吗？`)) return
  try {
    await deleteCourse(id)
    toast.success('已删除')
    await loadCourses()
    await loadRecentRecords()
  } catch (e: any) {
    toast.error('删除失败：' + (e.message || '未知错误'))
  }
}

// ============ 工具 ============

function getCourseNameById(id: number): string {
  const c = courses.value.find((c) => c.ID === id)
  return c ? c.CourseName : '未知'
}

// ============ 初始化 ============

onMounted(async () => {
  await Promise.all([loadChildUsers(), loadCourses()])
  await loadRecentRecords()
})
</script>
