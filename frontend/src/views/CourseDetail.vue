<template>
  <div v-if="course" class="max-w-4xl mx-auto space-y-6">
    <button @click="router.back()" class="text-purple-600 hover:text-purple-800 flex items-center gap-1 text-sm">← 返回</button>

    <div class="bg-white rounded-2xl shadow-md border border-gray-100 p-6">
      <h2 class="text-2xl font-bold">{{ course.CourseName }}</h2>
      <div class="grid grid-cols-2 sm:grid-cols-3 gap-4 mt-4 text-sm">
        <p><span class="text-gray-500">孩子：</span>{{ course.ChildName }}</p>
        <p><span class="text-gray-500">剩余：</span><strong :style="{ color: remainingColor }">{{ course.RemainingHours }}</strong> / {{ course.TotalHours }}</p>
        <p><span class="text-gray-500">单价：</span>¥{{ course.PricePerHour }}</p>
        <p v-if="course.Teacher"><span class="text-gray-500">老师：</span>{{ course.Teacher }}</p>
        <p v-if="course.Location"><span class="text-gray-500">地点：</span>{{ course.Location }}</p>
        <p><span class="text-gray-500">总花费：</span>¥{{ course.TotalPrice || 0 }}</p>
      </div>
      <div class="flex flex-wrap gap-3 mt-6">
        <button @click="openConsumeModal" class="py-2 px-5 rounded-xl font-medium transition flex items-center justify-center gap-2 bg-red-500 text-white hover:bg-red-600 shadow-md">📝 消耗课时</button>
        <button @click="openPurchaseModal" class="py-2 px-5 rounded-xl font-medium transition flex items-center justify-center gap-2 bg-green-500 text-white hover:bg-green-600 shadow-md">💰 新增课时</button>
      </div>
    </div>

    <!-- 交易流水 -->
    <div class="bg-white rounded-2xl shadow-md border border-gray-100 p-6">
      <h3 class="text-lg font-bold mb-4">📋 课时记录</h3>
      <div v-if="transactions.length === 0" class="text-center text-gray-400 py-6">暂无记录</div>
      <table v-else class="w-full text-sm">
        <thead>
          <tr class="border-b border-gray-200">
            <th class="text-left py-2">日期</th>
            <th class="text-left">变动</th>
            <th class="text-left">类型</th>
            <th class="text-left">金额</th>
            <th class="text-left">备注</th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="tx in transactions" :key="tx.ID" class="border-b border-gray-100">
            <td class="py-2">{{ formatDate(tx.TransactionDate) }}</td>
            <td :class="tx.ChangeAmount > 0 ? 'text-green-600' : 'text-red-600'">
              {{ tx.ChangeAmount > 0 ? '+' : '' }}{{ tx.ChangeAmount }}
            </td>
            <td>{{ tx.TransactionType }}</td>
            <td>{{ tx.PaidAmount ? '¥' + tx.PaidAmount : '-' }}</td>
            <td>{{ tx.Note || '-' }}</td>
          </tr>
        </tbody>
      </table>
    </div>

    <!-- 弹窗 -->
    <Modal v-model="showPurchaseModal" title="💰 新增课时" @confirm="handlePurchase">
      <div class="space-y-3">
        <div>
          <label class="block text-sm font-medium text-gray-700">增加课时数</label>
          <input v-model.number="purchaseForm.count" type="number" min="1" class="w-full rounded-xl border-gray-200 focus:border-purple-400 focus:ring-2 focus:ring-purple-200 transition p-2.5 text-sm" />
        </div>
        <div>
          <label class="block text-sm font-medium text-gray-700">类型</label>
          <select v-model="purchaseForm.type" class="w-full rounded-xl border-gray-200 focus:border-purple-400 focus:ring-2 focus:ring-purple-200 transition p-2.5 text-sm">
            <option value="add">购买/续费</option>
            <option value="gift">赠送</option>
          </select>
        </div>
        <div v-if="purchaseForm.type === 'add'">
          <label class="block text-sm font-medium text-gray-700">实付金额 (¥)</label>
          <input v-model.number="purchaseForm.price" type="number" min="0" step="0.01" class="w-full rounded-xl border-gray-200 focus:border-purple-400 focus:ring-2 focus:ring-purple-200 transition p-2.5 text-sm" />
        </div>
        <div>
          <label class="block text-sm font-medium text-gray-700">备注</label>
          <input v-model="purchaseForm.note" type="text" class="w-full rounded-xl border-gray-200 focus:border-purple-400 focus:ring-2 focus:ring-purple-200 transition p-2.5 text-sm" />
        </div>
      </div>
    </Modal>

    <Modal v-model="showConsumeModal" title="📝 消耗课时" @confirm="handleConsume">
      <div class="space-y-3">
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
  <div v-else class="text-center text-gray-400 py-12">加载中...</div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useCourseStore } from '@/stores/course'
import { consumeHours, addHours, getTransactions } from '@/api/course'
import Modal from '@/components/Modal.vue'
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
  return d.toLocaleDateString('zh-CN') + ' ' + d.toLocaleTimeString('zh-CN', { hour: '2-digit', minute: '2-digit' })
}

const loadTransactions = async () => {
  const id = Number(route.params.id)
  if (id) {
    transactions.value = await getTransactions(id)
  }
}

// 购买弹窗
const showPurchaseModal = ref(false)
const purchaseForm = ref({ count: 1, type: 'add' as 'add' | 'gift', price: 0, note: '' })
const openPurchaseModal = () => {
  showPurchaseModal.value = true
}
const handlePurchase = async () => {
  const id = Number(route.params.id)
  const { count, type, price, note } = purchaseForm.value
  if (!id || count < 1) return
  await addHours(id, count, type, type === 'add' ? price : 0, note)
  await store.loadCourseDetail(id)
  await loadTransactions()
  showPurchaseModal.value = false
}

// 消耗弹窗
const showConsumeModal = ref(false)
const consumeForm = ref({ count: 1, date: '', note: '' })
const openConsumeModal = () => {
  const today = new Date().toISOString().split('T')[0]
  consumeForm.value.date = today
  showConsumeModal.value = true
}
const handleConsume = async () => {
  const id = Number(route.params.id)
  const { count, date, note } = consumeForm.value
  if (!id || count < 1 || !date) return
  await consumeHours(id, count, note, date)
  await store.loadCourseDetail(id)
  await loadTransactions()
  showConsumeModal.value = false
}

onMounted(async () => {
  const id = Number(route.params.id)
  if (id) {
    await store.loadCourseDetail(id)
    await loadTransactions()
  }
})
</script>