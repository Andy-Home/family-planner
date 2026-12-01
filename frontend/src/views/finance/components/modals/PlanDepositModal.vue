<template>
  <Modal
    v-model="visible"
    :title="isWithdraw ? '从计划取出资金' : '存入计划'"
    @confirm="handleSubmit"
  >
    <div class="space-y-4">
      <p class="text-sm text-gray-600">
        {{
          isWithdraw ? '资金将退回账户自由支配余额。' : '资金将从账户自由支配余额中划拨到该计划。'
        }}
      </p>
      <div>
        <label class="block text-sm font-medium text-gray-700 mb-1">选择账户</label>
        <select
          v-model.number="form.AccountID"
          class="w-full rounded-xl border-gray-200 p-2.5 text-sm"
        >
          <option v-for="acc in financeStore.accounts" :key="acc.ID" :value="acc.ID">
            {{ acc.Name }}
          </option>
        </select>
      </div>
      <div>
        <label class="block text-sm font-medium text-gray-700 mb-1">金额 (元)</label>
        <input
          v-model.number="amountYuan"
          type="number"
          class="w-full rounded-xl border-gray-200 p-2.5 text-sm"
        />
      </div>
      <div>
        <label class="block text-sm font-medium text-gray-700 mb-1">{{
          isWithdraw ? '取出原因 (必填)' : '备注 (选填)'
        }}</label>
        <input
          v-model="form.Note"
          type="text"
          class="w-full rounded-xl border-gray-200 p-2.5 text-sm"
          :placeholder="isWithdraw ? '如：急用' : '选填'"
        />
      </div>
    </div>
  </Modal>
</template>

<script setup lang="ts">
import { ref, watch } from 'vue'
import Modal from '@/components/ui/Modal.vue'
import { useFinanceStore } from '@/stores/finance'
import { depositToPlan, withdrawFromPlan } from '@/api/finance'
import { toast } from '@/composables/useToast'

const props = defineProps<{
  modelValue: boolean
  planId: number
  isWithdraw: boolean
}>()
const emit = defineEmits<{ (e: 'update:modelValue', v: boolean): void; (e: 'success'): void }>()

const financeStore = useFinanceStore()
const visible = ref(props.modelValue)
const form = ref<any>({ AccountID: 0, Note: '' })
const amountYuan = ref(0)

watch(
  () => props.modelValue,
  (v) => {
    visible.value = v
    if (v) {
      form.value.AccountID = financeStore.accounts[0]?.ID || 0
      form.value.Note = ''
      amountYuan.value = 0
    }
  },
)
watch(visible, (v) => emit('update:modelValue', v))

const handleSubmit = async () => {
  if (amountYuan.value <= 0) return toast.warning('金额必须大于0')
  if (props.isWithdraw && !form.value.Note.trim()) return toast.warning('取出资金必须填写原因')

  try {
    const payload = {
      PlanID: props.planId,
      AccountID: form.value.AccountID,
      Amount: Math.round(amountYuan.value * 100), // 转分
      Reason: form.value.Note,
    }
    if (props.isWithdraw) {
      await withdrawFromPlan(payload)
      toast.success('取出成功')
    } else {
      await depositToPlan(payload)
      toast.success('存入成功')
    }
    visible.value = false
    emit('success')
  } catch (e: any) {
    toast.error(e.message)
  }
}
</script>
