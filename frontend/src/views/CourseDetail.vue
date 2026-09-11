<template>
  <div v-if="course" class="max-w-4xl mx-auto space-y-6">
    <button
      @click="router.back()"
      class="text-purple-600 hover:text-purple-800 flex items-center gap-1 text-sm"
    >
      ← 返回
    </button>

    <!-- 课程信息卡片 -->
    <div class="bg-white rounded-2xl shadow-md border border-gray-100 p-6">
      <h2 class="text-2xl font-bold">{{ course.CourseName }}</h2>
      <div class="grid grid-cols-2 sm:grid-cols-3 gap-4 mt-4 text-sm">
        <p><span class="text-gray-500">孩子：</span>{{ course.ChildName }}</p>
        <p>
          <span class="text-gray-500">剩余：</span>
          <strong :style="{ color: remainingColor }">{{ course.RemainingHours }}</strong>
          / {{ course.TotalHours }}
        </p>
        <p><span class="text-gray-500">单价：</span>¥{{ course.PricePerHour }}</p>
        <p v-if="course.Teacher"><span class="text-gray-500">老师：</span>{{ course.Teacher }}</p>
        <p v-if="course.Location"><span class="text-gray-500">地点：</span>{{ course.Location }}</p>
        <p><span class="text-gray-500">总花费：</span>¥{{ course.TotalPrice || 0 }}</p>
      </div>
      <div class="flex flex-wrap gap-3 mt-6">
        <button
          @click="openConsumeModal"
          class="py-2 px-5 rounded-xl font-medium transition flex items-center justify-center gap-2 bg-red-500 text-white hover:bg-red-600 shadow-md"
        >
          📝 消耗课时
        </button>
        <button
          @click="openPurchaseModal"
          class="py-2 px-5 rounded-xl font-medium transition flex items-center justify-center gap-2 bg-green-500 text-white hover:bg-green-600 shadow-md"
        >
          💰 新增课时
        </button>
      </div>
    </div>

    <!-- 交易流水 -->
    <div class="bg-white rounded-2xl shadow-md border border-gray-100 p-6">
      <h3 class="text-lg font-bold mb-4">📋 课时记录</h3>
      <div v-if="transactions.length === 0" class="text-center text-gray-400 py-6">
        暂无记录
      </div>
      <table v-else class="w-full text-sm">
        <thead>
          <tr class="border-b border-gray-200">
            <th class="text-center py-2">日期</th>
            <th class="text-center">变动</th>
            <th class="text-center">类型</th>
            <th class="text-center">金额</th>
            <th class="text-center">备注</th>
            <th class="text-center">操作</th>
          </tr>
        </thead>
        <tbody>
          <tr
            v-for="tx in transactions"
            :key="tx.ID"
            class="border-b border-gray-100 hover:bg-purple-50/50 transition"
          >
            <td class="py-2 text-center">{{ formatDate(tx.TransactionDate) }}</td>
            <td
              :class="tx.ChangeAmount > 0 ? 'text-green-600' : 'text-red-600'"
              class="font-semibold text-center"
            >
              {{ tx.ChangeAmount > 0 ? '+' : '' }}{{ tx.ChangeAmount }}
            </td>
            <td class="text-center">
              <span :class="getTransactionTypeColor(tx.TransactionType)" class="font-medium">
                {{ getTransactionTypeIcon(tx.TransactionType) }}
                {{ getTransactionTypeLabel(tx.TransactionType) }}
              </span>
            </td>
            <td class="text-center">{{ tx.PaidAmount ? '¥' + tx.PaidAmount : '-' }}</td>
            <td class="text-center">{{ tx.Note || '-' }}</td>
            <td class="text-center">
              <button
                @click="openEditTxModal(tx)"
                class="text-purple-600 hover:text-purple-800 text-xs font-medium"
              >
                ✏️ 编辑
              </button>
              <button
                @click="confirmDeleteTx(tx)"
                class="text-red-500 hover:text-red-700 text-xs font-medium ml-2"
              >
                🗑️ 删除
              </button>
            </td>
          </tr>
        </tbody>
      </table>
    </div>

    <!-- 新增课时弹窗 -->
    <Modal v-model="showPurchaseModal" title="💰 新增课时" @confirm="handlePurchase">
      <div class="space-y-3">
        <div>
          <label class="block text-sm font-medium text-gray-700">增加课时数</label>
          <input
            v-model.number="purchaseForm.count"
            type="number"
            step="0.5"
            min="0.5"
            class="w-full rounded-xl border-gray-200 focus:border-purple-400 focus:ring-2 focus:ring-purple-200 transition p-2.5 text-sm"
          />
        </div>
        <div>
          <label class="block text-sm font-medium text-gray-700">类型</label>
          <select
            v-model="purchaseForm.type"
            class="w-full rounded-xl border-gray-200 focus:border-purple-400 focus:ring-2 focus:ring-purple-200 transition p-2.5 text-sm"
          >
            <option value="add">购买/续费</option>
            <option value="gift">赠送</option>
          </select>
        </div>
        <div v-if="purchaseForm.type === 'add'">
          <label class="block text-sm font-medium text-gray-700">实付金额 (¥)</label>
          <input
            v-model.number="purchaseForm.price"
            type="number"
            min="0"
            step="0.01"
            class="w-full rounded-xl border-gray-200 focus:border-purple-400 focus:ring-2 focus:ring-purple-200 transition p-2.5 text-sm"
          />
        </div>
        <div>
          <label class="block text-sm font-medium text-gray-700">日期</label>
          <input
            v-model="purchaseForm.date"
            type="datetime-local"
            class="w-full rounded-xl border-gray-200 focus:border-purple-400 focus:ring-2 focus:ring-purple-200 transition p-2.5 text-sm"
          />
        </div>
        <div>
          <label class="block text-sm font-medium text-gray-700">备注</label>
          <input
            v-model="purchaseForm.note"
            type="text"
            class="w-full rounded-xl border-gray-200 focus:border-purple-400 focus:ring-2 focus:ring-purple-200 transition p-2.5 text-sm"
          />
        </div>
      </div>
    </Modal>

    <!-- 消耗课时弹窗 -->
    <Modal v-model="showConsumeModal" title="📝 消耗课时" @confirm="handleConsume">
      <div class="space-y-3">
        <div>
          <label class="block text-sm font-medium text-gray-700">消耗课时数</label>
          <input
            v-model.number="consumeForm.count"
            type="number"
            step="0.5"
            min="0.5"
            class="w-full rounded-xl border-gray-200 focus:border-purple-400 focus:ring-2 focus:ring-purple-200 transition p-2.5 text-sm"
          />
        </div>
        <div>
          <label class="block text-sm font-medium text-gray-700">上课日期</label>
          <input
            v-model="consumeForm.date"
            type="datetime-local"
            class="w-full rounded-xl border-gray-200 focus:border-purple-400 focus:ring-2 focus:ring-purple-200 transition p-2.5 text-sm"
          />
        </div>
        <div>
          <label class="block text-sm font-medium text-gray-700">备注</label>
          <input
            v-model="consumeForm.note"
            type="text"
            class="w-full rounded-xl border-gray-200 focus:border-purple-400 focus:ring-2 focus:ring-purple-200 transition p-2.5 text-sm"
            placeholder="例如：第3单元"
          />
        </div>
      </div>
    </Modal>

    <!-- 编辑交易弹窗（抽取组件） -->
    <TransactionEditModal
      v-model="showEditTxModal"
      :transaction="editingTx"
      :course-id="Number(route.params.id)"
      @updated="onTxUpdated"
    />
  </div>
  <div v-else class="text-center text-gray-400 py-12">加载中...</div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useCourseStore } from '@/stores/course'
import { consumeHours, addHours, getTransactions, deleteTransaction } from '@/api/course'
import Modal from '@/components/Modal.vue'
import TransactionEditModal from '@/components/TransactionEditModal.vue'
import {
  getTransactionTypeLabel,
  getTransactionTypeColor,
  getTransactionTypeIcon,
} from '@/utils/transaction'
import type { CourseTransaction } from '@/types/course'

const route = useRoute()
const router = useRouter()
const store = useCourseStore()
const course = computed(() => store.currentCourse)

const transactions = ref<CourseTransaction[]>([])

const remainingColor = computed(() => {
  if (!course.value) return '#2d3436'
  const rem = course.value.RemainingHours || 0
  if (rem <= 0) return '#e17055'
  if (rem <= 5) return '#fdcb6e'
  return '#2d3436'
})

const formatDate = (dateStr: string) => {
  const d = new Date(dateStr)
  return (
    d.toLocaleDateString('zh-CN') +
    ' ' +
    d.toLocaleTimeString('zh-CN', { hour: '2-digit', minute: '2-digit' })
  )
}

const loadTransactions = async () => {
  const id = Number(route.params.id)
  if (id) {
    transactions.value = await getTransactions(id)
  }
}

// ---------- 新增课时 ----------
const showPurchaseModal = ref(false)
const purchaseForm = ref({
  count: 1,
  type: 'add' as 'add' | 'gift',
  price: 0,
  date: '',
  note: '',
})

const openPurchaseModal = () => {
  const now = new Date()
  const localDate = new Date(now.getTime() - now.getTimezoneOffset() * 60000)
    .toISOString()
    .slice(0, 16)
  purchaseForm.value = { count: 1, type: 'add', price: 0, date: localDate, note: '' }
  showPurchaseModal.value = true
}

const handlePurchase = async () => {
  const id = Number(route.params.id)
  const { count, type, price, date, note } = purchaseForm.value
  if (!id || count <= 0) return
  await addHours(
    id,
    count,
    type,
    type === 'add' ? price : 0,
    note,
    new Date(date).toISOString()
  )
  await store.loadCourseDetail(id)
  await loadTransactions()
  showPurchaseModal.value = false
}

// ---------- 消耗课时 ----------
const showConsumeModal = ref(false)
const consumeForm = ref({ count: 1, date: '', note: '' })

const openConsumeModal = () => {
  const now = new Date()
  const localDate = new Date(now.getTime() - now.getTimezoneOffset() * 60000)
    .toISOString()
    .slice(0, 16)
  consumeForm.value = { count: 1, date: localDate, note: '' }
  showConsumeModal.value = true
}

const handleConsume = async () => {
  const id = Number(route.params.id)
  const { count, date, note } = consumeForm.value
  if (!id || count <= 0 || !date) return
  await consumeHours(id, count, note, new Date(date).toISOString())
  await store.loadCourseDetail(id)
  await loadTransactions()
  showConsumeModal.value = false
}

// ---------- 编辑交易 ----------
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
  if (!confirm('确定删除这条记录吗？\n删除后可在回收站中恢复，数据不会丢失。')) return
  try {
    await deleteTransaction(Number(route.params.id), tx.ID)
    await store.loadCourseDetail(Number(route.params.id))
    await loadTransactions()
  } catch (error: any) {
    alert('删除失败：' + (error.message || '未知错误'))
  }
}

// ---------- 生命周期 ----------
onMounted(async () => {
  const id = Number(route.params.id)
  if (id) {
    await store.loadCourseDetail(id)
    await loadTransactions()
  }
})
</script>