<template>
  <Modal
    :model-value="modelValue"
    :title="form.ID ? '编辑碎片' : '新建碎片'"
    @update:model-value="emit('update:modelValue', $event)"
    @confirm="handleSubmit"
  >
    <div class="space-y-3">
      <div>
        <label class="block text-sm font-medium text-gray-700 mb-1">名称</label>
        <input
          v-model="form.Name"
          type="text"
          class="w-full rounded-xl border-gray-200 p-2.5 text-sm"
        />
      </div>

      <div>
        <label class="block text-sm font-medium text-gray-700 mb-1">图标</label>
        <div class="flex items-center gap-3">
          <div
            class="w-16 h-16 rounded-xl flex items-center justify-center overflow-hidden flex-shrink-0 border-2 border-dashed border-gray-200"
            :style="form.IconURL ? {} : { backgroundColor: (form.Color || '#7c3aed') + '15' }"
          >
            <RewardIcon :image-url="form.IconURL" :emoji="form.Icon" size="lg" />
          </div>
          <div class="flex-1 space-y-2">
            <button
              type="button"
              :disabled="uploading"
              class="w-full py-2 rounded-lg bg-gray-100 text-gray-700 text-sm hover:bg-gray-200 transition disabled:opacity-50"
              @click="triggerUpload"
            >
              {{ uploading ? '上传中...' : '📷 上传图片' }}
            </button>
            <div class="flex items-center gap-2">
              <span class="text-xs text-gray-400">或 emoji：</span>
              <input
                v-model="form.Icon"
                type="text"
                maxlength="4"
                class="w-16 rounded-lg border-gray-200 p-1.5 text-sm text-center"
                placeholder="💎"
              />
              <button
                v-if="form.IconURL"
                type="button"
                class="text-xs text-red-500 hover:text-red-700"
                @click="form.IconURL = ''"
              >
                移除图片
              </button>
            </div>
          </div>
        </div>
        <input
          ref="fileInputRef"
          type="file"
          class="hidden"
          accept="image/png,image/jpeg,image/gif,image/webp,image/svg+xml"
          @change="onFileChange"
        />
        <p class="text-xs text-gray-400 mt-1.5">推荐使用 256×256 透明背景的 PNG 或 SVG</p>
      </div>

      <div>
        <label class="block text-sm font-medium text-gray-700 mb-1">颜色</label>
        <input
          v-model="form.Color"
          type="color"
          class="w-full h-[42px] rounded-xl border-gray-200 p-1 cursor-pointer"
        />
      </div>
    </div>
  </Modal>
</template>

<script setup lang="ts">
import { ref, watch } from 'vue'
import Modal from '@/components/ui/Modal.vue'
import RewardIcon from '@/components/business/RewardIcon.vue'
import { createFragmentType, updateFragmentType, type FragmentType } from '@/api/fragment'
import { toast } from '@/composables/useToast'
import { useRewardImageUpload } from '@/composables/useRewardImageUpload'

const props = defineProps<{
  modelValue: boolean
  typeData?: FragmentType | null
}>()
const emit = defineEmits<{
  (e: 'update:modelValue', v: boolean): void
  (e: 'success'): void
}>()

const { uploading, handleChange } = useRewardImageUpload()
const fileInputRef = ref<HTMLInputElement>()
function triggerUpload() {
  fileInputRef.value?.click()
}

const form = ref({ ID: 0, Name: '', Icon: '💎', Color: '#7c3aed', IconURL: '' })
const submitting = ref(false)

watch(
  () => props.typeData,
  (t) => {
    form.value = t
      ? {
          ID: t.ID,
          Name: t.Name,
          Icon: t.Icon || '💎',
          Color: t.Color || '#7c3aed',
          IconURL: t.IconURL || '',
        }
      : { ID: 0, Name: '', Icon: '💎', Color: '#7c3aed', IconURL: '' }
  },
  { immediate: true },
)

async function onFileChange(e: Event) {
  const url = await handleChange(e)
  if (url) form.value.IconURL = url
}

async function handleSubmit() {
  if (!form.value.Name.trim()) {
    toast.warning('请输入名称')
    return
  }
  if (submitting.value) return
  submitting.value = true
  try {
    const payload = {
      Name: form.value.Name,
      Icon: form.value.Icon,
      Color: form.value.Color,
      IconURL: form.value.IconURL,
    }
    if (form.value.ID) {
      await updateFragmentType(form.value.ID, payload)
    } else {
      await createFragmentType(payload)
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
