<template>
  <Modal v-model="visible" title="账户互转" @confirm="handleSubmit">
    <div class="space-y-4">
      <div class="grid grid-cols-1 sm:grid-cols-2 gap-4">
        <div>
          <label class="block text-sm font-medium text-gray-700 mb-1">转出账户</label>
          <select
            v-model.number="form.FromAccountID"
            class="w-full rounded-xl border-gray-200 p-2.5 text-sm"
          >
            <option v-for="acc in financeStore.accounts" :key="acc.ID" :value="acc.ID">
              {{ acc.Name }}
            </option>
          </select>
        </div>
        <div>
          <label class="block text-sm font-medium text-gray-700 mb-1">转入账户</label>
          <select
            v-model.number="form.ToAccountID"
            class="w-full rounded-xl border-gray-200 p-2.5 text-sm"
          >
            <option v-for="acc in financeStore.accounts" :key="acc.ID" :value="acc.ID">
              {{ acc.Name }}
            </option>
          </select>
        </div>
      </div>
      <div>
        <label class="block text-sm font-medium text-gray-700 mb-1">金额 (元)</label>
        <input
          v-model.number="amountYuan"
          type="number"
          class="w-full rounded-xl border-gray-200 p-2.5 text-sm"
        />
      </div>
    </div>
  </Modal>
</template>

<script setup lang="ts">
import { ref, watch } from 'vue'
import Modal from '@/components/ui/Modal.vue'
import { useFinanceStore } from '@/stores/finance'
import { createTransfer } from '@/api/finance'
import { toast } from '@/composables/useToast'

const props = defineProps<{ modelValue: boolean }>()
const emit = defineEmits<{ (e: 'update:modelValue', v: boolean): void; (e: 'success'): void }>()

const financeStore = useFinanceStore()
const visible = ref(props.modelValue)
const form = ref<any>({
  FromAccountID: 0,
  ToAccountID: 0,
  Date: new Date().toISOString().split('T')[0],
  Note: '',
})
const amountYuan = ref(0)

watch(
  () => props.modelValue,
  (v) => {
    visible.value = v
    if (v) {
      form.value.FromAccountID = financeStore.accounts[0]?.ID || 0
      form.value.ToAccountID = financeStore.accounts[1]?.ID || 0
      amountYuan.value = 0
    }
  },
)
watch(visible, (v) => emit('update:modelValue', v))

const handleSubmit = async () => {
  if (amountYuan.value <= 0) return toast.warning('金额必须大于0')
  if (form.value.FromAccountID === form.value.ToAccountID)
    return toast.warning('转出和转入账户不能相同')
  try {
    await createTransfer({
      ...form.value,
      Amount: Math.round(amountYuan.value * 100), // 转分
      Date: new Date(form.value.Date + 'T12:00:00').toISOString(),
    })
    toast.success('转账成功')
    visible.value = false
    emit('success')
  } catch (e: any) {
    toast.error(e.message)
  }
}
</script>
