<template>
  <Modal
    v-model="visible"
    :title="form.Type === 'income' ? '记收入' : '记支出'"
    @confirm="handleSubmit"
  >
    <div class="space-y-4">
      <div>
        <label class="block text-sm font-medium text-gray-700 mb-1">选择账户</label>
        <select
          v-model.number="form.AccountID"
          class="w-full rounded-xl border-gray-200 p-2.5 text-sm"
        >
          <option v-for="acc in financeStore.accounts" :key="acc.ID" :value="acc.ID">
            {{ acc.Name }} (可支配 ¥{{ (acc.UnallocatedBalance / 100).toFixed(2) }})
          </option>
        </select>
      </div>
      <div>
        <label class="block text-sm font-medium text-gray-700 mb-1">金额 (元)</label>
        <input
          v-model.number="amountYuan"
          type="number"
          class="w-full rounded-xl border-gray-200 p-2.5 text-xl font-bold"
        />
      </div>
      <div>
        <label class="block text-sm font-medium text-gray-700 mb-1">分类</label>
        <select
          v-model.number="form.CategoryID"
          class="w-full rounded-xl border-gray-200 p-2.5 text-sm"
        >
          <option v-for="c in categories" :key="c.ID" :value="c.ID">{{ c.Name }}</option>
        </select>
      </div>
      <div>
        <label class="block text-sm font-medium text-gray-700 mb-1">日期</label>
        <DatePicker v-model="form.Date" />
      </div>
      <div>
        <label class="block text-sm font-medium text-gray-700 mb-1">备注</label>
        <input
          v-model="form.Note"
          type="text"
          class="w-full rounded-xl border-gray-200 p-2.5 text-sm"
          placeholder="选填"
        />
      </div>
    </div>
  </Modal>
</template>

<script setup lang="ts">
import { ref, watch } from 'vue'
import Modal from '@/components/ui/Modal.vue'
import DatePicker from '@/components/ui/DatePicker.vue'
import { useFinanceStore } from '@/stores/finance'
import { createTransaction, type Category } from '@/api/finance'
import { toast } from '@/composables/useToast'

const props = defineProps<{
  modelValue: boolean
  type: 'income' | 'expense'
  categories: Category[]
  defaultAccountId?: number
}>()
const emit = defineEmits<{ (e: 'update:modelValue', v: boolean): void; (e: 'success'): void }>()

const financeStore = useFinanceStore()
const visible = ref(props.modelValue)
const form = ref<any>({})
const amountYuan = ref(0)

watch(
  () => props.modelValue,
  (v) => {
    visible.value = v
    if (v) {
      form.value = {
        AccountID: props.defaultAccountId || financeStore.accounts[0]?.ID,
        CategoryID: props.categories.find((c) => c.Type === props.type)?.ID || 0,
        Type: props.type,
        Date: new Date().toISOString().split('T')[0],
        Note: '',
      }
      amountYuan.value = 0
    }
  },
)
watch(visible, (v) => emit('update:modelValue', v))

const handleSubmit = async () => {
  if (amountYuan.value <= 0) return toast.warning('金额必须大于0')
  try {
    await createTransaction({
      ...form.value,
      Amount: Math.round(amountYuan.value * 100), // 转分
      Date: new Date(form.value.Date + 'T12:00:00').toISOString(),
    })
    toast.success('记账成功')
    visible.value = false
    emit('success')
  } catch (e: any) {
    toast.error(e.message)
  }
}
</script>
