<template>
  <Modal
    :model-value="modelValue"
    title="✏️ 编辑交易记录"
    @update:model-value="$emit('update:modelValue', $event)"
    @confirm="handleConfirm"
  >
    <div class="space-y-3">
      <div>
        <label class="block text-sm font-medium text-gray-700">类型</label>
        <select
          v-model="form.TransactionType"
          class="w-full rounded-xl border-gray-200 focus:border-purple-400 focus:ring-2 focus:ring-purple-200 transition p-2.5 text-sm"
        >
          <option value="add">购买</option>
          <option value="gift">赠送</option>
          <option value="consume">消耗</option>
        </select>
      </div>

      <div>
        <label class="block text-sm font-medium text-gray-700">
          {{ form.TransactionType === 'consume' ? '消耗课时数' : '增加课时数' }}
        </label>
        <input
          v-model.number="form.ChangeAmount"
          type="number"
          step="0.5"
          min="0.5"
          class="w-full rounded-xl border-gray-200 focus:border-purple-400 focus:ring-2 focus:ring-purple-200 transition p-2.5 text-sm"
        />
      </div>

      <div v-if="form.TransactionType === 'add'">
        <label class="block text-sm font-medium text-gray-700">实付金额 (¥)</label>
        <input
          v-model.number="form.PaidAmount"
          type="number"
          min="0"
          step="0.01"
          class="w-full rounded-xl border-gray-200 focus:border-purple-400 focus:ring-2 focus:ring-purple-200 transition p-2.5 text-sm"
        />
      </div>

      <div>
        <label class="block text-sm font-medium text-gray-700">日期</label>
        <input
          v-model="form.TransactionDate"
          type="datetime-local"
          class="w-full rounded-xl border-gray-200 focus:border-purple-400 focus:ring-2 focus:ring-purple-200 transition p-2.5 text-sm"
        />
      </div>

      <div>
        <label class="block text-sm font-medium text-gray-700">备注</label>
        <input
          v-model="form.Note"
          type="text"
          class="w-full rounded-xl border-gray-200 focus:border-purple-400 focus:ring-2 focus:ring-purple-200 transition p-2.5 text-sm"
        />
      </div>
    </div>
  </Modal>
</template>

<script setup lang="ts">
import { ref, watch } from 'vue'
import Modal from './Modal.vue'
import type { CourseTransaction } from '@/types/course'
import { updateTransaction } from '@/api/course'

const props = defineProps<{
  modelValue: boolean
  transaction: CourseTransaction | null
  courseId: number
}>()

const emit = defineEmits<{
  (e: 'update:modelValue', value: boolean): void
  (e: 'updated'): void
}>()

const form = ref({
  ChangeAmount: 1,
  TransactionType: 'add',
  TransactionDate: '',
  Note: '',
  PaidAmount: 0,
})

watch(
  () => props.transaction,
  (tx) => {
    if (!tx) return
    const d = new Date(tx.TransactionDate)
    const localDate = new Date(d.getTime() - d.getTimezoneOffset() * 60000)
      .toISOString()
      .slice(0, 16)
    form.value = {
      ChangeAmount: Math.abs(tx.ChangeAmount),
      TransactionType: tx.TransactionType,
      TransactionDate: localDate,
      Note: tx.Note || '',
      PaidAmount: tx.PaidAmount || 0,
    }
  },
  { immediate: true }
)

const handleConfirm = async () => {
  if (!props.transaction) return
  if (form.value.ChangeAmount <= 0) {
    alert('请填写有效的课时数量')
    return
  }

  const changeAmount =
    form.value.TransactionType === 'consume'
      ? -Math.abs(form.value.ChangeAmount)
      : Math.abs(form.value.ChangeAmount)

  try {
    await updateTransaction(props.courseId, props.transaction.ID, {
      ChangeAmount: changeAmount,
      TransactionType: form.value.TransactionType,
      TransactionDate: new Date(form.value.TransactionDate).toISOString(),
      Note: form.value.Note,
      PaidAmount: form.value.TransactionType === 'add' ? form.value.PaidAmount : 0,
    })
    emit('updated')
    emit('update:modelValue', false)
  } catch (error: any) {
    alert('更新失败：' + (error.message || '未知错误'))
  }
}
</script>