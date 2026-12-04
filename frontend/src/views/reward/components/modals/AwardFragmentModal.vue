<template>
  <Modal
    :model-value="modelValue"
    title="🎁 手动发放碎片"
    @update:model-value="emit('update:modelValue', $event)"
    @confirm="handleSubmit"
  >
    <div class="space-y-3">
      <div>
        <label class="block text-sm font-medium text-gray-700 mb-1">
          给孩子 <span class="text-red-500">*</span>
        </label>
        <select
          v-model.number="form.ChildUserID"
          class="w-full rounded-xl border-gray-200 p-2.5 text-sm"
        >
          <option :value="0">请选择</option>
          <option v-for="u in childUsers" :key="u.ID" :value="u.ID">
            {{ u.DisplayName }}
          </option>
        </select>
      </div>

      <div>
        <label class="block text-sm font-medium text-gray-700 mb-1">
          碎片类型 <span class="text-red-500">*</span>
        </label>
        <select
          v-model.number="form.FragmentTypeID"
          class="w-full rounded-xl border-gray-200 p-2.5 text-sm"
        >
          <option :value="0">请选择</option>
          <option v-for="t in types" :key="t.ID" :value="t.ID">{{ t.Icon }} {{ t.Name }}</option>
        </select>
      </div>

      <div>
        <label class="block text-sm font-medium text-gray-700 mb-1">
          数量 <span class="text-red-500">*</span>
        </label>
        <input
          v-model.number="form.Amount"
          type="number"
          min="1"
          class="w-full rounded-xl border-gray-200 p-2.5 text-sm"
        />
      </div>

      <div>
        <label class="block text-sm font-medium text-gray-700 mb-1">备注</label>
        <input
          v-model="form.Note"
          type="text"
          placeholder="例如：周末表现好"
          class="w-full rounded-xl border-gray-200 p-2.5 text-sm"
        />
      </div>
    </div>
  </Modal>
</template>

<script setup lang="ts">
import { ref, watch } from 'vue'
import Modal from '@/components/ui/Modal.vue'
import { awardFragment, type FragmentType } from '@/api/fragment'
import type { User } from '@/api/auth'
import { toast } from '@/composables/useToast'

const props = defineProps<{
  modelValue: boolean
  types: FragmentType[]
  childUsers: User[]
}>()
const emit = defineEmits<{
  (e: 'update:modelValue', v: boolean): void
  (e: 'success'): void
}>()

const form = ref({ ChildUserID: 0, FragmentTypeID: 0, Amount: 1, Note: '' })
const submitting = ref(false)

watch(
  () => props.modelValue,
  (v) => {
    if (v) {
      // 打开时重置，默认选第一个碎片类型
      form.value = {
        ChildUserID: 0,
        FragmentTypeID: props.types[0]?.ID || 0,
        Amount: 1,
        Note: '',
      }
    }
  },
)

async function handleSubmit() {
  if (!form.value.ChildUserID) {
    toast.warning('请选择孩子')
    return
  }
  if (!form.value.FragmentTypeID) {
    toast.warning('请选择碎片类型')
    return
  }
  if (form.value.Amount <= 0) {
    toast.warning('数量必须大于 0')
    return
  }
  if (submitting.value) return
  submitting.value = true
  try {
    await awardFragment({ ...form.value })
    const childName =
      props.childUsers.find((u) => u.ID === form.value.ChildUserID)?.DisplayName || ''
    const typeName = props.types.find((t) => t.ID === form.value.FragmentTypeID)?.Name || ''
    toast.success(`已给 ${childName} 发放 ${form.value.Amount} 个${typeName}`)
    emit('update:modelValue', false)
    emit('success')
  } catch (e: any) {
    toast.error('发放失败：' + (e.message || '未知错误'))
  } finally {
    submitting.value = false
  }
}
</script>
