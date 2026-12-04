<template>
  <Modal
    :model-value="modelValue"
    :title="form.ID ? '编辑规则' : '新建规则'"
    @update:model-value="emit('update:modelValue', $event)"
    @confirm="handleSubmit"
  >
    <div class="space-y-3">
      <div>
        <label class="block text-sm font-medium text-gray-700 mb-1">任务模板</label>
        <select
          v-model.number="form.TodoTemplateID"
          class="w-full rounded-xl border-gray-200 p-2.5 text-sm"
        >
          <option :value="0">请选择</option>
          <option v-for="t in templates" :key="t.ID" :value="t.ID">{{ t.Title }}</option>
        </select>
      </div>

      <div>
        <label class="block text-sm font-medium text-gray-700 mb-1">碎片类型</label>
        <select
          v-model.number="form.FragmentTypeID"
          class="w-full rounded-xl border-gray-200 p-2.5 text-sm"
        >
          <option :value="0">请选择</option>
          <option v-for="t in types" :key="t.ID" :value="t.ID">{{ t.Icon }} {{ t.Name }}</option>
        </select>
      </div>

      <div>
        <label class="block text-sm font-medium text-gray-700 mb-1">每次完成掉落</label>
        <input
          v-model.number="form.AmountPerCompletion"
          type="number"
          min="1"
          class="w-full rounded-xl border-gray-200 p-2.5 text-sm"
        />
      </div>
    </div>
  </Modal>
</template>

<script setup lang="ts">
import { ref, watch } from 'vue'
import Modal from '@/components/ui/Modal.vue'
import {
  createFragmentRule,
  updateFragmentRule,
  type FragmentRule,
  type FragmentType,
} from '@/api/fragment'
import type { TodoTemplate } from '@/api/todo'
import { toast } from '@/composables/useToast'

const props = defineProps<{
  modelValue: boolean
  ruleData?: FragmentRule | null
  types: FragmentType[]
  templates: TodoTemplate[]
}>()
const emit = defineEmits<{
  (e: 'update:modelValue', v: boolean): void
  (e: 'success'): void
}>()

const form = ref({ ID: 0, TodoTemplateID: 0, FragmentTypeID: 0, AmountPerCompletion: 1 })
const submitting = ref(false)

watch(
  () => props.ruleData,
  (r) => {
    form.value = r
      ? {
          ID: r.ID,
          TodoTemplateID: r.TodoTemplateID,
          FragmentTypeID: r.FragmentTypeID,
          AmountPerCompletion: r.AmountPerCompletion,
        }
      : { ID: 0, TodoTemplateID: 0, FragmentTypeID: 0, AmountPerCompletion: 1 }
  },
  { immediate: true },
)

async function handleSubmit() {
  if (!form.value.TodoTemplateID || !form.value.FragmentTypeID) {
    toast.warning('请选择模板和碎片类型')
    return
  }
  if (form.value.AmountPerCompletion <= 0) {
    toast.warning('掉落数量必须大于 0')
    return
  }
  if (submitting.value) return
  submitting.value = true
  try {
    const payload = {
      TodoTemplateID: form.value.TodoTemplateID,
      FragmentTypeID: form.value.FragmentTypeID,
      AmountPerCompletion: form.value.AmountPerCompletion,
    }
    if (form.value.ID) {
      await updateFragmentRule(form.value.ID, payload)
    } else {
      await createFragmentRule(payload)
    }
    toast.success('已保存')
    emit('update:modelValue', false)
    emit('success')
  } catch (e: any) {
    toast.error('保存失败：' + (e.message || '未知错误'))
  } finally {
    submitting.value = false
  }
}
</script>
