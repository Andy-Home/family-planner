<template>
  <Modal v-model="visible" :title="form.ID ? '编辑账户' : '新建账户'" @confirm="handleSubmit">
    <div class="space-y-4">
      <div>
        <label class="block text-sm font-medium text-gray-700 mb-1">账户名称</label>
        <input
          v-model="form.Name"
          type="text"
          class="w-full rounded-xl border-gray-200 p-2.5 text-sm"
          placeholder="如：招行工资卡"
        />
      </div>
      <div class="grid grid-cols-1 sm:grid-cols-2 gap-4">
        <div>
          <label class="block text-sm font-medium text-gray-700 mb-1">用途分组</label>
          <select v-model="form.Group" class="w-full rounded-xl border-gray-200 p-2.5 text-sm">
            <option value="dynamic_expense">动态支出</option>
            <option value="savings">储蓄账户</option>
            <option value="fixed_expense">固定支出</option>
          </select>
        </div>
        <div>
          <label class="block text-sm font-medium text-gray-700 mb-1">载体类型</label>
          <select
            v-model="form.CarrierType"
            class="w-full rounded-xl border-gray-200 p-2.5 text-sm"
          >
            <option value="bank_card">银行卡</option>
            <option value="alipay">支付宝</option>
            <option value="wechat">微信</option>
            <option value="cash">现金</option>
          </select>
        </div>
      </div>
      <div>
        <label class="block text-sm font-medium text-gray-700 mb-1">初始余额 (元)</label>
        <input
          v-model.number="initialBalanceYuan"
          type="number"
          class="w-full rounded-xl border-gray-200 p-2.5 text-sm"
          :disabled="!!form.ID"
        />
        <p v-if="form.ID" class="text-xs text-gray-400 mt-1">已有流水的账户不可修改初始余额</p>
      </div>
      <div class="flex items-center gap-2">
        <input v-model="form.AllowOverdraft" type="checkbox" class="rounded" />
        <span class="text-sm text-gray-700">允许透支</span>
      </div>
    </div>
  </Modal>
</template>

<script setup lang="ts">
import { ref, watch } from 'vue'
import Modal from '@/components/ui/Modal.vue'
import { createAccount, updateAccount } from '@/api/finance'
import { toast } from '@/composables/useToast'

const props = defineProps<{
  modelValue: boolean
  accountData?: any | null
}>()
const emit = defineEmits<{ (e: 'update:modelValue', v: boolean): void; (e: 'success'): void }>()

const visible = ref(props.modelValue)
const form = ref<any>({})
const initialBalanceYuan = ref(0)

watch(
  () => props.modelValue,
  (v) => {
    visible.value = v
  },
)
watch(visible, (v) => emit('update:modelValue', v))

watch(
  () => props.accountData,
  (acc) => {
    if (acc) {
      form.value = { ...acc }
      initialBalanceYuan.value = acc.InitialBalance / 100
    } else {
      form.value = {
        Name: '',
        Group: 'dynamic_expense',
        CarrierType: 'bank_card',
        AllowOverdraft: false,
      }
      initialBalanceYuan.value = 0
    }
  },
  { immediate: true },
)

const handleSubmit = async () => {
  try {
    const payload = { ...form.value, InitialBalance: Math.round(initialBalanceYuan.value * 100) }
    if (payload.ID) {
      await updateAccount(payload.ID, payload)
      toast.success('更新成功')
    } else {
      await createAccount({ ...payload, HolderID: 1 })
      toast.success('创建成功')
    }
    visible.value = false
    emit('success')
  } catch (e: any) {
    toast.error(e.message)
  }
}
</script>
