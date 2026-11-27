<template>
  <Modal v-model="visible" :title="form.ID ? '编辑计划' : '新建计划'" @confirm="handleSubmit">
    <div class="space-y-4">
      <div>
        <label class="block text-sm font-medium text-gray-700 mb-1">计划名称</label>
        <input
          v-model="form.Name"
          type="text"
          class="w-full rounded-xl border-gray-200 p-2.5 text-sm"
        />
      </div>
      <div>
        <label class="block text-sm font-medium text-gray-700 mb-1">目标金额 (元，选填)</label>
        <input
          v-model.number="targetYuan"
          type="number"
          class="w-full rounded-xl border-gray-200 p-2.5 text-sm"
        />
      </div>
      <div>
        <label class="block text-sm font-medium text-gray-700 mb-1">优先级 (越小越优先)</label>
        <input
          v-model.number="form.Priority"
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
import { createPlan, updatePlan } from '@/api/finance'
import { toast } from '@/composables/useToast'

const props = defineProps<{ modelValue: boolean; planData?: any | null }>()
const emit = defineEmits<{ (e: 'update:modelValue', v: boolean): void; (e: 'success'): void }>()

const visible = ref(props.modelValue)
const form = ref<any>({})
const targetYuan = ref(0)

watch(
  () => props.modelValue,
  (v) => {
    visible.value = v
    if (v) {
      if (props.planData) {
        form.value = { ...props.planData }
        targetYuan.value = props.planData.TargetAmount / 100
      } else {
        form.value = { Name: '', Priority: 0 }
        targetYuan.value = 0
      }
    }
  },
)
watch(visible, (v) => emit('update:modelValue', v))

const handleSubmit = async () => {
  if (!form.value.Name.trim()) return toast.warning('请输入名称')
  try {
    const payload = { ...form.value, TargetAmount: Math.round(targetYuan.value * 100) }
    if (payload.ID) {
      await updatePlan(payload.ID, payload)
      toast.success('更新成功')
    } else {
      await createPlan(payload)
      toast.success('创建成功')
    }
    visible.value = false
    emit('success')
  } catch (e: any) {
    toast.error(e.message)
  }
}
</script>
