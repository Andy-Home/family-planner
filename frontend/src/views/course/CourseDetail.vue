<template>
  <div
    v-if="course"
    class="max-w-4xl mx-auto space-y-6"
  >
    <router-link
      to="/courses"
      class="text-purple-600 hover:text-purple-800 flex items-center gap-1 text-sm"
    >
      ← 返回课程列表
    </router-link>

    <!-- 课程信息卡片 -->
    <div class="bg-white rounded-2xl shadow-md border border-gray-100 p-6">
      <div class="flex items-center gap-2 mb-2">
        <h2 class="text-2xl font-bold">
          {{ course.CourseName }}
        </h2>
        <span
          v-if="course.CourseType === 'period'"
          class="text-xs px-2 py-0.5 rounded-full bg-purple-100 text-purple-600"
        >
          📅 周期卡
        </span>
        <span
          v-else
          class="text-xs px-2 py-0.5 rounded-full bg-blue-100 text-blue-600"
        >
          📚 课时卡
        </span>
      </div>
      <div class="grid grid-cols-2 sm:grid-cols-3 gap-4 mt-4 text-sm">
        <p><span class="text-gray-500">孩子：</span>{{ course.ChildName || course.ChildUserID }}</p>

        <!-- 课时卡信息 -->
        <template v-if="course.CourseType === 'hourly'">
          <p>
            <span class="text-gray-500">剩余：</span>
            <strong :style="{ color: remainingColor }">{{ course.RemainingHours }}</strong>
            / {{ course.TotalHours }}
          </p>
          <p><span class="text-gray-500">单价：</span>¥{{ course.PricePerHour }}</p>
        </template>

        <!-- 周期卡信息 -->
        <template v-else>
          <p>
            <span class="text-gray-500">周期：</span>{{ formatDateOnly(course.PeriodStart!) }} ~
            {{ formatDateOnly(course.PeriodEnd!) }}
          </p>
        </template>

        <p v-if="course.Teacher">
          <span class="text-gray-500">老师：</span>{{ course.Teacher }}
        </p>
        <p v-if="course.Location">
          <span class="text-gray-500">地点：</span>{{ course.Location }}
        </p>
        <p><span class="text-gray-500">总花费：</span>¥{{ course.TotalPrice || 0 }}</p>
      </div>

      <!-- 课时卡：操作按钮 -->
      <div
        v-if="course.CourseType === 'hourly'"
        class="flex flex-wrap gap-3 mt-6"
      >
        <button
          class="py-2 px-5 rounded-xl font-medium transition flex items-center justify-center gap-2 bg-red-500 text-white hover:bg-red-600 shadow-md"
          @click="openConsumeModal"
        >
          📝 消耗课时
        </button>
        <button
          class="py-2 px-5 rounded-xl font-medium transition flex items-center justify-center gap-2 bg-green-500 text-white hover:bg-green-600 shadow-md"
          @click="openPurchaseModal"
        >
          💰 新增课时
        </button>
      </div>
    </div>

    <!-- ============ 周期卡专属区域 ============ -->
    <template v-if="course.CourseType === 'period'">
      <!-- 统计卡片 -->
      <div class="grid grid-cols-3 gap-3">
        <div class="bg-white rounded-2xl shadow-sm border border-gray-100 p-4 text-center">
          <div class="text-3xl font-bold text-purple-600">
            {{ visitStats.TotalVisits }}
          </div>
          <div class="text-xs text-gray-500 mt-1">
            累计打卡
          </div>
        </div>
        <div class="bg-white rounded-2xl shadow-sm border border-gray-100 p-4 text-center">
          <div
            class="text-3xl font-bold"
            :style="{ color: daysColor }"
          >
            {{ visitStats.RemainingDays }}
          </div>
          <div class="text-xs text-gray-500 mt-1">
            剩余天数
          </div>
        </div>
        <div class="bg-white rounded-2xl shadow-sm border border-gray-100 p-4 text-center">
          <div class="text-3xl font-bold text-orange-500">
            {{ Math.round(visitStats.ProgressPct) }}%
          </div>
          <div class="text-xs text-gray-500 mt-1">
            有效期进度
          </div>
        </div>
      </div>

      <!-- 打卡按钮 -->
      <div class="bg-white rounded-2xl shadow-sm border border-gray-100 p-6">
        <button
          v-if="!hasVisitedToday && !isExpired"
          class="w-full py-3 rounded-xl bg-purple-600 text-white font-medium hover:bg-purple-700 shadow-md flex items-center justify-center gap-2"
          @click="handleCheckIn()"
        >
          ✅ 今天已上课，打卡
        </button>
        <div
          v-else-if="hasVisitedToday"
          class="w-full py-3 rounded-xl bg-green-50 text-green-600 font-medium text-center border border-green-200"
        >
          ✅ 今天已打卡
        </div>
        <div
          v-else
          class="w-full py-3 rounded-xl bg-gray-100 text-gray-400 font-medium text-center"
        >
          ⏰ 课程已过期
        </div>
        <div class="text-xs text-gray-400 mt-2 text-center">
          打卡日历中可点击日期补录或取消
        </div>
      </div>

      <!-- 打卡日历 -->
      <div class="bg-white rounded-2xl shadow-sm border border-gray-100 p-4">
        <div class="flex items-center justify-between mb-3">
          <button
            class="p-2 rounded-full hover:bg-gray-100 transition"
            @click="prevVisitMonth"
          >
            ◀
          </button>
          <span class="text-base font-semibold">{{ visitYear }}年{{ visitMonth + 1 }}月</span>
          <button
            class="p-2 rounded-full hover:bg-gray-100 transition"
            @click="nextVisitMonth"
          >
            ▶
          </button>
        </div>
        <div class="grid grid-cols-7 gap-1">
          <div
            v-for="d in ['日', '一', '二', '三', '四', '五', '六']"
            :key="d"
            class="text-center text-xs text-gray-500 py-1"
          >
            {{ d }}
          </div>
          <div
            v-for="cell in visitCalendarDays"
            :key="cell.key"
            class="aspect-square flex items-center justify-center text-xs rounded-lg cursor-pointer transition select-none"
            :class="{
              'text-gray-300 cursor-default': !cell.isCurrentMonth,
              'bg-purple-600 text-white font-semibold': cell.hasVisit,
              'bg-gray-50 text-gray-700 hover:bg-purple-100': cell.isCurrentMonth && !cell.hasVisit,
              'ring-2 ring-purple-400': cell.isToday && !cell.hasVisit,
            }"
            @click="handleDateClick(cell)"
          >
            {{ cell.day }}
          </div>
        </div>
      </div>

      <!-- 打卡记录 -->
      <div class="bg-white rounded-2xl shadow-sm border border-gray-100 p-4">
        <h3 class="text-lg font-bold mb-3">
          📋 打卡记录（{{ visits.length }}）
        </h3>
        <div
          v-if="visits.length === 0"
          class="text-center py-6 text-gray-400 text-sm"
        >
          暂无记录
        </div>
        <div
          v-else
          class="space-y-1.5 max-h-80 overflow-y-auto"
        >
          <div
            v-for="v in visits"
            :key="v.ID"
            class="flex items-center gap-3 p-2 hover:bg-gray-50 rounded-lg text-sm"
          >
            <span class="text-lg">📅</span>
            <span class="flex-1">{{ formatDateOnly(v.VisitDate) }}</span>
            <span
              v-if="v.SourceType === 'todo'"
              class="text-xs px-1.5 py-0.5 rounded bg-purple-50 text-purple-600"
            >
              待办
            </span>
            <span
              v-if="v.Note"
              class="text-xs text-gray-400"
            >{{ v.Note }}</span>
            <button
              class="text-red-400 hover:text-red-600 text-xs ml-1"
              title="删除"
              @click="handleDeleteVisit(v)"
            >
              🗑️
            </button>
          </div>
        </div>
      </div>
    </template>

    <!-- ============ 课时卡专属：交易流水 ============ -->
    <div
      v-if="course.CourseType === 'hourly'"
      class="bg-white rounded-2xl shadow-md border border-gray-100 p-6"
    >
      <h3 class="text-lg font-bold mb-4">
        📋 课时记录
      </h3>
      <div
        v-if="transactions.length === 0"
        class="text-center text-gray-400 py-6"
      >
        暂无记录
      </div>
      <table
        v-else
        class="w-full text-sm"
      >
        <thead>
          <tr class="border-b border-gray-200">
            <th class="text-center py-2">
              日期
            </th>
            <th class="text-center">
              变动
            </th>
            <th class="text-center">
              类型
            </th>
            <th class="text-center">
              金额
            </th>
            <th class="text-center">
              备注
            </th>
            <th class="text-center">
              操作
            </th>
          </tr>
        </thead>
        <tbody>
          <tr
            v-for="tx in transactions"
            :key="tx.ID"
            class="border-b border-gray-100"
          >
            <td class="py-2 text-center">
              {{ formatDateOnly(tx.TransactionDate) }}
            </td>
            <td
              :class="tx.ChangeAmount > 0 ? 'text-green-600' : 'text-red-600'"
              class="font-semibold text-center"
            >
              {{ tx.ChangeAmount > 0 ? '+' : '' }}{{ tx.ChangeAmount }}
            </td>
            <td class="text-center">
              <span
                :class="getTransactionTypeColor(tx.TransactionType)"
                class="font-medium"
              >
                {{ getTransactionTypeIcon(tx.TransactionType) }}
                {{ getTransactionTypeLabel(tx.TransactionType) }}
              </span>
            </td>
            <td class="text-center">
              {{ tx.PaidAmount ? '¥' + tx.PaidAmount : '-' }}
            </td>
            <td class="text-center">
              {{ tx.Note || '-' }}
            </td>
            <td class="text-center">
              <button
                class="text-purple-600 hover:text-purple-800 text-xs font-medium"
                @click="openEditTxModal(tx)"
              >
                ✏️ 编辑
              </button>
              <button
                class="text-red-500 hover:text-red-700 text-xs font-medium ml-2"
                @click="confirmDeleteTx(tx)"
              >
                🗑️ 删除
              </button>
            </td>
          </tr>
        </tbody>
      </table>
    </div>

    <!-- ============ 课时卡弹窗 ============ -->
    <Modal
      v-if="course.CourseType === 'hourly'"
      v-model="showPurchaseModal"
      title="💰 新增课时"
      @confirm="handlePurchase"
    >
      <div class="space-y-3">
        <div>
          <label class="block text-sm font-medium text-gray-700">增加课时数</label>
          <input
            v-model.number="purchaseForm.count"
            type="number"
            step="0.5"
            min="0.5"
            class="w-full rounded-xl border-gray-200 p-2.5 text-sm"
          >
        </div>
        <div>
          <label class="block text-sm font-medium text-gray-700">类型</label>
          <select
            v-model="purchaseForm.type"
            class="w-full rounded-xl border-gray-200 p-2.5 text-sm"
          >
            <option value="add">
              购买/续费
            </option>
            <option value="gift">
              赠送
            </option>
          </select>
        </div>
        <div v-if="purchaseForm.type === 'add'">
          <label class="block text-sm font-medium text-gray-700">实付金额 (¥)</label>
          <input
            v-model.number="purchaseForm.price"
            type="number"
            min="0"
            step="0.01"
            class="w-full rounded-xl border-gray-200 p-2.5 text-sm"
          >
        </div>
        <div>
          <label class="block text-sm font-medium text-gray-700">日期</label>
          <DatePicker v-model="purchaseForm.date" />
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

    <Modal
      v-if="course.CourseType === 'hourly'"
      v-model="showConsumeModal"
      title="📝 消耗课时"
      @confirm="handleConsume"
    >
      <div class="space-y-3">
        <div>
          <label class="block text-sm font-medium text-gray-700">消耗课时数</label>
          <input
            v-model.number="consumeForm.count"
            type="number"
            step="0.5"
            min="0.5"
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
            placeholder="例如：第3单元"
          >
        </div>
      </div>
    </Modal>

    <!-- 编辑交易弹窗（抽取组件） -->
    <TransactionEditModal
      v-if="course.CourseType === 'hourly'"
      v-model="showEditTxModal"
      :transaction="editingTx"
      :course-id="course.ID"
      @updated="onTxUpdated"
    />
  </div>
  <div
    v-else
    class="text-center text-gray-400 py-12"
  >
    加载中...
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'
import { useRoute } from 'vue-router'
import { useCourseStore } from '@/stores/course'
import {
  consumeHours,
  addHours,
  getTransactions,
  deleteTransaction,
  checkIn,
  listVisits,
  deleteVisit,
  getVisitStats,
  type CourseVisit,
  type VisitStats,
  type CourseTransaction,
} from '@/api/course'
import { toLocalDateString, formatDateOnly } from '@/utils/date'
import Modal from '@/components/ui/Modal.vue'
import DatePicker from '@/components/ui/DatePicker.vue'
import TransactionEditModal from '@/views/course/components/TransactionEditModal.vue'
import {
  getTransactionTypeLabel,
  getTransactionTypeColor,
  getTransactionTypeIcon,
} from '@/utils/transaction'
import { toast } from '@/composables/useToast'

const route = useRoute()
const store = useCourseStore()
const course = computed(() => store.currentCourse)

const transactions = ref<CourseTransaction[]>([])

// ============ 周期卡状态 ============

const visits = ref<CourseVisit[]>([])
const visitStats = ref<VisitStats>({
  TotalVisits: 0,
  TotalDays: 0,
  RemainingDays: 0,
  ProgressPct: 0,
})

const visitYear = ref(new Date().getFullYear())
const visitMonth = ref(new Date().getMonth())

// ============ 计算属性 ============

const remainingColor = computed(() => {
  if (!course.value) return '#2d3436'
  const rem = course.value.RemainingHours || 0
  if (rem <= 0) return '#e17055'
  if (rem <= 3) return '#fdcb6e'
  return '#2d3436'
})

const daysColor = computed(() => {
  const d = visitStats.value.RemainingDays
  if (d <= 0) return '#ef4444'
  if (d <= 7) return '#f59e0b'
  return '#10b981'
})

const hasVisitedToday = computed(() => {
  const today = new Date()
  today.setHours(0, 0, 0, 0)
  return visits.value.some((v) => {
    const d = new Date(v.VisitDate)
    d.setHours(0, 0, 0, 0)
    return d.getTime() === today.getTime()
  })
})

const isExpired = computed(() => {
  if (!course.value?.PeriodEnd) return false
  const today = new Date()
  today.setHours(23, 59, 59, 999)
  return today > new Date(course.value.PeriodEnd)
})

const visitCalendarDays = computed(() => {
  const year = visitYear.value
  const month = visitMonth.value
  const firstDay = new Date(year, month, 1).getDay()
  const daysInMonth = new Date(year, month + 1, 0).getDate()
  const today = new Date()

  const visitMap = new Set<string>()
  for (const v of visits.value) {
    const d = new Date(v.VisitDate)
    if (d.getFullYear() === year && d.getMonth() === month) {
      visitMap.add(`${d.getFullYear()}-${d.getMonth()}-${d.getDate()}`)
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
      hasVisit: false,
    })
  }
  for (let d = 1; d <= daysInMonth; d++) {
    const date = new Date(year, month, d)
    days.push({
      key: `${year}-${month}-${d}`,
      day: d,
      date,
      isCurrentMonth: true,
      isToday: date.toDateString() === today.toDateString(),
      hasVisit: visitMap.has(`${year}-${month}-${d}`),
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
      hasVisit: false,
    })
  }
  return days
})

// ============ 数据加载 ============

const loadTransactions = async () => {
  const id = Number(route.params.id)
  if (id && course.value?.CourseType === 'hourly') {
    transactions.value = await getTransactions(id)
  }
}

const loadVisits = async () => {
  const id = Number(route.params.id)
  if (id && course.value?.CourseType === 'period') {
    try {
      visits.value = await listVisits(id, 200)
      visitStats.value = await getVisitStats(id)
    } catch (e) {
      console.error('加载打卡失败', e)
    }
  }
}

// ============ 课时卡操作 ============

const showPurchaseModal = ref(false)
const purchaseForm = ref({ count: 1, type: 'add' as 'add' | 'gift', price: 0, date: '', note: '' })

const openPurchaseModal = () => {
  const now = new Date()
  const y = now.getFullYear()
  const m = String(now.getMonth() + 1).padStart(2, '0')
  const d = String(now.getDate()).padStart(2, '0')
  purchaseForm.value = { count: 1, type: 'add', price: 0, date: `${y}-${m}-${d}`, note: '' }
  showPurchaseModal.value = true
}

const handlePurchase = async () => {
  const id = Number(route.params.id)
  const { count, type, price, date, note } = purchaseForm.value
  if (!id || count <= 0) return
  await addHours(id, {
    AddAmount: 10,
    TransType: type,
    PaidAmount: type === 'add' ? price : 0,
    Note: note,
    TransactionDate: date,
  })
  await store.loadCourseDetail(id)
  await loadTransactions()
  showPurchaseModal.value = false
  toast.success('已增加课时')
}

// ---------- 消耗课时 ----------
const showConsumeModal = ref(false)
const consumeForm = ref({ count: 1, date: '', note: '' })

const openConsumeModal = () => {
  const now = new Date()
  const y = now.getFullYear()
  const m = String(now.getMonth() + 1).padStart(2, '0')
  const d = String(now.getDate()).padStart(2, '0')
  consumeForm.value = { count: 1, date: `${y}-${m}-${d}`, note: '' }
  showConsumeModal.value = true
}

const handleConsume = async () => {
  const id = Number(route.params.id)
  const { count, date, note } = consumeForm.value
  if (!id || count <= 0 || !date) return
  await consumeHours(id, {
    ConsumeAmount: count,
    Note: note,
    TransactionDate: date,
  })
  await store.loadCourseDetail(id)
  await loadTransactions()
  showConsumeModal.value = false
  toast.success('已消耗课时')
}

// ============ 交易编辑 ============

const showEditTxModal = ref(false)
const editingTx = ref<CourseTransaction | null>(null)

const openEditTxModal = (tx: CourseTransaction) => {
  editingTx.value = tx
  showEditTxModal.value = true
}

const onTxUpdated = async () => {
  const id = Number(route.params.id)
  await store.loadCourseDetail(id)
  await loadTransactions()
}

const confirmDeleteTx = async (tx: CourseTransaction) => {
  if (!confirm('确定删除这条记录吗？')) return
  try {
    await deleteTransaction(Number(route.params.id), tx.ID)
    await store.loadCourseDetail(Number(route.params.id))
    await loadTransactions()
    toast.success('已删除')
  } catch (e: any) {
    toast.error('删除失败：' + (e.message || '未知错误'))
  }
}

// ============ 周期卡操作 ============

async function handleCheckIn(date?: Date) {
  if (!course.value) return
  try {
    await checkIn(course.value.ID, {
      VisitDate: date ? toLocalDateString(date) : undefined,
    })
    toast.success('已打卡')
    await loadVisits()
  } catch (e: any) {
    toast.error('打卡失败：' + (e.message || '未知错误'))
  }
}

async function handleDateClick(cell: any) {
  if (!course.value || !cell.isCurrentMonth) return

  if (cell.hasVisit) {
    // 取消打卡
    const dateStr = `${cell.date.getFullYear()}-${cell.date.getMonth()}-${cell.date.getDate()}`
    const visit = visits.value.find((v) => {
      const d = new Date(v.VisitDate)
      return `${d.getFullYear()}-${d.getMonth()}-${d.getDate()}` === dateStr
    })
    if (visit && confirm(`确定取消 ${formatDateOnly(visit.VisitDate)} 的打卡吗？`)) {
      try {
        await deleteVisit(course.value.ID, visit.ID)
        toast.success('已取消')
        await loadVisits()
      } catch (e: any) {
        toast.error('取消失败：' + (e.message || '未知错误'))
      }
    }
    return
  }

  // 补录打卡
  if (confirm(`确定补录 ${cell.date.toLocaleDateString('zh-CN')} 的打卡吗？`)) {
    await handleCheckIn(cell.date)
  }
}

async function handleDeleteVisit(v: CourseVisit) {
  if (!course.value) return
  if (!confirm(`确定删除 ${formatDateOnly(v.VisitDate)} 的打卡记录吗？`)) return
  try {
    await deleteVisit(course.value.ID, v.ID)
    toast.success('已删除')
    await loadVisits()
  } catch (e: any) {
    toast.error('删除失败：' + (e.message || '未知错误'))
  }
}

function prevVisitMonth() {
  if (visitMonth.value === 0) {
    visitMonth.value = 11
    visitYear.value--
  } else {
    visitMonth.value--
  }
}

function nextVisitMonth() {
  if (visitMonth.value === 11) {
    visitMonth.value = 0
    visitYear.value++
  } else {
    visitMonth.value++
  }
}

// ============ 初始化 ============

onMounted(async () => {
  const id = Number(route.params.id)
  if (id) {
    await store.loadCourseDetail(id)
    if (course.value?.CourseType === 'hourly') {
      await loadTransactions()
    } else if (course.value?.CourseType === 'period') {
      await loadVisits()
    }
  }
})
</script>
