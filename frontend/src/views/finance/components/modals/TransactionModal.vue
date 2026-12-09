<template>
  <Modal
    v-model="visible"
    :title="isEditing ? '编辑交易' : props.type === 'income' ? '记收入' : '记支出'"
    @confirm="handleSubmit"
  >
    <div class="space-y-4">
      <!-- 金额 -->
      <div>
        <label class="block text-sm font-medium text-gray-700 mb-1">
          金额（元）<span class="text-red-500">*</span>
        </label>
        <input
          v-model.number="amountInput"
          type="number"
          step="0.01"
          class="w-full rounded-xl border-gray-200 p-2.5 text-sm"
          placeholder="0.00"
        />
      </div>

      <!-- 账户 -->
      <div>
        <label class="block text-sm font-medium text-gray-700 mb-1">账户</label>
        <select
          v-model.number="accountId"
          class="w-full rounded-xl border-gray-200 p-2.5 text-sm disabled:bg-gray-100 disabled:text-gray-500"
          :disabled="isEditing"
        >
          <option :value="0">请选择账户</option>
          <option v-for="acc in accounts" :key="acc.ID" :value="acc.ID">
            {{ acc.Name }}（¥{{ (acc.Balance / 100).toFixed(2) }}）
          </option>
        </select>
        <p v-if="isEditing" class="text-xs text-gray-400 mt-1">编辑时不可修改账户</p>
      </div>

      <!-- 分类 -->
      <div>
        <label class="block text-sm font-medium text-gray-700 mb-1">
          分类<span class="text-red-500">*</span>
        </label>
        <select v-model.number="categoryId" class="w-full rounded-xl border-gray-200 p-2.5 text-sm">
          <option :value="0">请选择分类</option>
          <option v-for="cat in filteredCategories" :key="cat.ID" :value="cat.ID">
            {{ cat.Icon }} {{ cat.Name }}
          </option>
        </select>
      </div>

      <!-- ⭐ 日期时间 -->
      <div>
        <label class="block text-sm font-medium text-gray-700 mb-1">日期时间</label>
        <input
          v-model="dateInput"
          type="datetime-local"
          class="w-full rounded-xl border-gray-200 p-2.5 text-sm"
        />
        <p class="text-xs text-gray-400 mt-1">本地时区：{{ localTimezoneLabel }}</p>
      </div>

      <!-- 备注 -->
      <div>
        <label class="block text-sm font-medium text-gray-700 mb-1">备注</label>
        <input
          v-model="note"
          type="text"
          class="w-full rounded-xl border-gray-200 p-2.5 text-sm"
          placeholder="可选"
        />
      </div>
    </div>
  </Modal>
</template>

<script setup lang="ts">
import { ref, computed, watch } from 'vue'
import Modal from '@/components/ui/Modal.vue'
import {
  createTransaction,
  updateTransaction,
  type CreateTransactionPayload,
  type UpdateTransactionPayload,
} from '@/api/finance'
import { useFinanceStore } from '@/stores/finance'
import { toast } from '@/composables/useToast'

const props = defineProps<{
  modelValue: boolean
  type: 'income' | 'expense'
  categories: Array<{ ID: number; Name: string; Type: string; Icon: string }>
  defaultAccountId?: number
  transactionData?: any | null
}>()

const emit = defineEmits<{
  (e: 'update:modelValue', v: boolean): void
  (e: 'success'): void
}>()

const financeStore = useFinanceStore()

const visible = ref(props.modelValue)
const isEditing = computed(() => !!props.transactionData?.ID)
const accounts = computed(() => financeStore.accounts)

const amountInput = ref<number>(0)
const accountId = ref<number>(0)
const categoryId = ref<number>(0)
const dateInput = ref<string>('') // "YYYY-MM-DDTHH:mm"
const note = ref<string>('')

const filteredCategories = computed(() => props.categories.filter((c) => c.Type === props.type))

const localTimezoneLabel = computed(() => {
  const offset = -new Date().getTimezoneOffset()
  const sign = offset >= 0 ? '+' : '-'
  const absOffset = Math.abs(offset)
  const hours = String(Math.floor(absOffset / 60)).padStart(2, '0')
  const minutes = String(absOffset % 60).padStart(2, '0')
  return `UTC${sign}${hours}:${minutes}`
})

// ⭐ 本地时间 → "YYYY-MM-DDTHH:mm"
function toLocalDateTimeInput(date: string | Date): string {
  const d = new Date(date)
  if (isNaN(d.getTime())) return ''
  const year = d.getFullYear()
  const month = String(d.getMonth() + 1).padStart(2, '0')
  const day = String(d.getDate()).padStart(2, '0')
  const hours = String(d.getHours()).padStart(2, '0')
  const minutes = String(d.getMinutes()).padStart(2, '0')
  return `${year}-${month}-${day}T${hours}:${minutes}`
}

// ⭐ "YYYY-MM-DDTHH:mm" → RFC3339 带时区
function toIsoWithTimezone(datetimeLocal: string): string {
  const d = new Date(datetimeLocal)
  if (isNaN(d.getTime())) {
    // 兜底：用当前时间
    return new Date().toISOString()
  }
  const offset = -d.getTimezoneOffset()
  const sign = offset >= 0 ? '+' : '-'
  const absOffset = Math.abs(offset)
  const offsetHours = String(Math.floor(absOffset / 60)).padStart(2, '0')
  const offsetMinutes = String(absOffset % 60).padStart(2, '0')

  const year = d.getFullYear()
  const month = String(d.getMonth() + 1).padStart(2, '0')
  const day = String(d.getDate()).padStart(2, '0')
  const h = String(d.getHours()).padStart(2, '0')
  const m = String(d.getMinutes()).padStart(2, '0')
  const s = String(d.getSeconds()).padStart(2, '0')

  return `${year}-${month}-${day}T${h}:${m}:${s}${sign}${offsetHours}:${offsetMinutes}`
}

watch(
  () => props.modelValue,
  (v) => {
    visible.value = v
    if (v) {
      if (props.transactionData) {
        // 编辑模式：预填
        const tx = props.transactionData
        amountInput.value = tx.Amount / 100
        accountId.value = tx.AccountID
        categoryId.value = tx.CategoryID
        dateInput.value = toLocalDateTimeInput(tx.Date) // ⭐ 保留时间
        note.value = tx.Note || ''
      } else {
        // 新建模式
        amountInput.value = 0
        accountId.value = props.defaultAccountId || 0
        categoryId.value = 0
        dateInput.value = toLocalDateTimeInput(new Date())
        note.value = ''
      }
    }
  },
  { immediate: true },
)

watch(visible, (v) => emit('update:modelValue', v))

watch(
  () => props.defaultAccountId,
  (id) => {
    if (!isEditing.value && visible.value && accountId.value === 0) {
      accountId.value = id || 0
    }
  },
)

async function handleSubmit() {
  if (amountInput.value <= 0) {
    toast.warning('请输入金额')
    return
  }
  if (accountId.value === 0) {
    toast.warning('请选择账户')
    return
  }
  if (categoryId.value === 0) {
    toast.warning('请选择分类')
    return
  }
  if (!dateInput.value) {
    toast.warning('请选择日期时间')
    return
  }

  try {
    const isoDate = toIsoWithTimezone(dateInput.value) // ⭐ 转 RFC3339 带时区

    if (isEditing.value) {
      const payload: UpdateTransactionPayload = {
        CategoryID: categoryId.value,
        Amount: Math.round(amountInput.value * 100),
        Date: isoDate,
        Note: note.value,
      }
      await updateTransaction(props.transactionData.ID, payload)
      toast.success('修改成功')
    } else {
      const payload: CreateTransactionPayload = {
        AccountID: accountId.value,
        CategoryID: categoryId.value,
        Type: props.type,
        Amount: Math.round(amountInput.value * 100),
        Date: isoDate,
        Note: note.value,
      }
      await createTransaction(payload)
      toast.success(props.type === 'income' ? '收入已记录' : '支出已记录')
    }
    visible.value = false
    emit('success')
  } catch (e: any) {
    toast.error(e.message || '操作失败')
  }
}
</script>
