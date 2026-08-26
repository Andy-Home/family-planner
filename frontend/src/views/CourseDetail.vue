<template>
  <div class="container mx-auto p-4" v-if="store.currentCourse">
    <button @click="router.back()" class="text-blue-500 hover:underline mb-4">← 返回</button>
    <div class="border rounded-lg p-6 shadow">
      <h2 class="text-2xl font-bold">{{ store.currentCourse.CourseName }}</h2>
      <p>孩子：{{ store.currentCourse.ChildName }}</p>
      <p>剩余课时：{{ store.currentCourse.RemainingHours }} / {{ store.currentCourse.TotalHours }}</p>
      <p>单价：¥{{ store.currentCourse.PricePerHour }}</p>
      <p v-if="store.currentCourse.Teacher">老师：{{ store.currentCourse.Teacher }}</p>
      <p v-if="store.currentCourse.Location">上课地点：{{ store.currentCourse.Location }}</p>
      <div class="mt-4 flex gap-2">
        <button @click="showConsumeModal = true" class="bg-yellow-500 text-white px-4 py-2 rounded hover:bg-yellow-600">消耗课时</button>
        <button @click="showAddModal = true" class="bg-green-500 text-white px-4 py-2 rounded hover:bg-green-600">新增课时</button>
      </div>
    </div>

    <!-- 课时流水 -->
    <div class="mt-6">
      <h3 class="text-xl font-semibold mb-2">课时记录</h3>
      <table class="w-full border-collapse border">
        <thead>
          <tr class="bg-gray-100">
            <th class="border p-2">日期</th>
            <th class="border p-2">变动</th>
            <th class="border p-2">类型</th>
            <th class="border p-2">金额</th>
            <th class="border p-2">备注</th>
          </tr>
        </thead>
        <tbody>
          <!-- 这里使用独立的 transactions 变量 -->
          <tr v-for="tx in transactions" :key="tx.ID">
            <td class="border p-2">{{ formatDate(tx.TransactionDate) }}</td>
            <td class="border p-2" :class="tx.ChangeAmount > 0 ? 'text-green-600' : 'text-red-600'">
              {{ tx.ChangeAmount > 0 ? '+' : '' }}{{ tx.ChangeAmount }}
            </td>
            <td class="border p-2">{{ tx.TransactionType }}</td>
            <td class="border p-2">{{ tx.PaidAmount ? '¥' + tx.PaidAmount : '-' }}</td>
            <td class="border p-2">{{ tx.Note || '-' }}</td>
          </tr>
          <tr v-if="transactions.length === 0">
            <td colspan="5" class="text-center text-gray-400 p-2">暂无记录</td>
          </tr>
        </tbody>
      </table>
    </div>

    <!-- 消耗课时对话框 -->
    <Modal v-model="showConsumeModal" title="消耗课时" @confirm="handleConsume">
    <div class="mb-2">
        <label>消耗课时数</label>
        <input v-model.number="consumeAmount" type="number" step="0.5" min="0.5" class="border p-2 w-full" />
    </div>
    <div class="mb-2">
        <label>时间</label>
        <input v-model="consumeDate" type="datetime-local" class="border p-2 w-full" />
    </div>
    <div class="mb-2">
        <label>备注</label>
        <input v-model="consumeNote" type="text" class="border p-2 w-full" placeholder="例如：英语课" />
    </div>
    </Modal>

    <!-- 新增课时对话框 -->
    <Modal v-model="showAddModal" title="增加课时" @confirm="handleAdd">
      <div class="mb-2">
        <label>增加课时数</label>
        <input v-model.number="addAmount" type="number" step="0.5" min="0.5" class="border p-2 w-full" />
      </div>
      <div class="mb-2">
        <label>类型</label>
        <select v-model="addType" class="border p-2 w-full">
          <option value="add">购买/续费</option>
          <option value="gift">赠送</option>
        </select>
      </div>
      <div class="mb-2">
          <label>时间</label>
          <input v-model="addDate" type="datetime-local" class="border p-2 w-full" />
      </div>
      <div v-if="addType === 'add'" class="mb-2">
        <label>实付金额 (¥)</label>
        <input v-model.number="paidAmount" type="number" step="0.01" min="0" class="border p-2 w-full" />
      </div>
      <div class="mb-2">
        <label>备注</label>
        <input v-model="addNote" type="text" class="border p-2 w-full" placeholder="备注信息" />
      </div>
    </Modal>
  </div>
  <div v-else class="p-4 text-center text-gray-500">加载中...</div>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useCourseStore } from '@/stores/course'
import { getTransactions } from '@/api/course'
import type { CourseTransaction } from '@/types/course'
import { consumeHours, addHours } from '@/api/course'
import Modal from '@/components/Modal.vue'

const route = useRoute()
const router = useRouter()
const store = useCourseStore()

const transactions = ref<CourseTransaction[]>([])

const showConsumeModal = ref(false)
const consumeAmount = ref(1)
const consumeNote = ref('')
const consumeDate = ref('')  // 初始空，使用当前时间
const addDate = ref('')

const showAddModal = ref(false)
const addAmount = ref(1)
const addType = ref<'add' | 'gift'>('add')
const paidAmount = ref(0)
const addNote = ref('')

const formatDate = (dateStr: string) => {
  return new Date(dateStr).toLocaleString()
}

// 刷新流水的方法
const refreshTransactions = async (courseId: number) => {
  transactions.value = await getTransactions(courseId)
}

const handleConsume = async () => {
  if (!store.currentCourse) return
  const date = consumeDate.value || new Date().toISOString().slice(0, 16)
  try {
    await consumeHours(store.currentCourse.ID, consumeAmount.value, consumeNote.value, date)
    await store.loadCourseDetail(store.currentCourse.ID)
    showConsumeModal.value = false
    consumeAmount.value = 1
    consumeNote.value = ''
    await refreshTransactions(store.currentCourse.ID)
  } catch (e) {
    alert('操作失败：' + (e as Error).message)
  }
}

const handleAdd = async () => {
  if (!store.currentCourse) return
  const date = addDate.value || new Date().toISOString().slice(0, 16)
  try {
    await addHours(
      store.currentCourse.ID,
      addAmount.value,
      addType.value,
      addType.value === 'add' ? paidAmount.value : 0,
      addNote.value,
      date
    )
    await store.loadCourseDetail(store.currentCourse.ID)
    showAddModal.value = false
    addAmount.value = 1
    addNote.value = ''
    paidAmount.value = 0
    await refreshTransactions(store.currentCourse.ID)
  } catch (e) {
    alert('操作失败：' + (e as Error).message)
  }
}

onMounted(async () => {
  const id = parseInt(route.params.id as string)
  if (id) {
    store.loadCourseDetail(id)
    await Promise.all([
      store.loadCourseDetail(id),
      refreshTransactions(id)
    ])
  }
})
</script>