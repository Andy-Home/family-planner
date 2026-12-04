<template>
  <Modal
    :model-value="modelValue"
    :title="form.ID ? '编辑兑换规则' : '新建兑换规则'"
    @update:model-value="emit('update:modelValue', $event)"
    @confirm="handleSubmit"
  >
    <div class="space-y-3">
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
        <label class="block text-sm font-medium text-gray-700 mb-1">奖励名称</label>
        <input
          v-model="form.RewardName"
          type="text"
          placeholder="如：奶茶券"
          class="w-full rounded-xl border-gray-200 p-2.5 text-sm"
        />
      </div>

      <div>
        <label class="block text-sm font-medium text-gray-700 mb-1">券图片（可选）</label>
        <div class="flex items-center gap-3">
          <div
            class="w-16 h-16 rounded-xl flex items-center justify-center overflow-hidden flex-shrink-0 border-2 border-dashed border-gray-200 bg-orange-50"
          >
            <RewardIcon :image-url="form.RewardImage" emoji="🎫" size="lg" />
          </div>
          <div class="flex-1 space-y-2">
            <button
              type="button"
              :disabled="uploading"
              class="w-full py-2 rounded-lg bg-gray-100 text-gray-700 text-sm hover:bg-gray-200 transition disabled:opacity-50"
              @click="triggerUpload"
            >
              {{ uploading ? '上传中...' : '📷 上传券图片' }}
            </button>
            <button
              v-if="form.RewardImage"
              type="button"
              class="text-xs text-red-500 hover:text-red-700"
              @click="form.RewardImage = ''"
            >
              移除图片
            </button>
          </div>
        </div>
        <input
          ref="fileInputRef"
          type="file"
          class="hidden"
          accept="image/png,image/jpeg,image/gif,image/webp,image/svg+xml"
          @change="onFileChange"
        />
      </div>

      <div>
        <label class="block text-sm font-medium text-gray-700 mb-2">
          阶梯（碎片数 → 券张数）
        </label>
        <div v-for="(tier, idx) in form.Tiers" :key="idx" class="flex items-center gap-2 mb-2">
          <input
            v-model.number="tier.cost"
            type="number"
            min="1"
            class="w-20 rounded-lg border-gray-200 p-2 text-sm text-center"
          />
          <span class="text-gray-400">个换</span>
          <input
            v-model.number="tier.amount"
            type="number"
            min="1"
            class="w-20 rounded-lg border-gray-200 p-2 text-sm text-center"
          />
          <span class="text-gray-400">张</span>
          <button class="text-red-400 text-sm ml-auto" @click="form.Tiers.splice(idx, 1)">
            🗑️
          </button>
        </div>
        <button
          class="text-purple-600 text-sm font-medium"
          @click="form.Tiers.push({ cost: 1, amount: 1 })"
        >
          + 添加档位
        </button>
      </div>

      <div class="flex items-center gap-2">
        <input v-model="form.Active" type="checkbox" class="rounded" />
        <span class="text-sm text-gray-700">启用</span>
      </div>
    </div>
  </Modal>
</template>

<script setup lang="ts">
import { ref, watch } from 'vue'
import Modal from '@/components/ui/Modal.vue'
import RewardIcon from '@/components/business/RewardIcon.vue'
import {
  createRedemptionRule,
  updateRedemptionRule,
  type RedemptionRule,
  type Tier,
} from '@/api/credit'
import type { FragmentType } from '@/api/fragment'
import { parseTiers } from '@/utils/format'
import { toast } from '@/composables/useToast'
import { useRewardImageUpload } from '@/composables/useRewardImageUpload'

const props = defineProps<{
  modelValue: boolean
  ruleData?: RedemptionRule | null
  types: FragmentType[]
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

const DEFAULT_TIERS: Tier[] = [
  { cost: 3, amount: 1 },
  { cost: 5, amount: 2 },
]

const form = ref({
  ID: 0,
  FragmentTypeID: 0,
  RewardName: '',
  RewardImage: '',
  Tiers: [...DEFAULT_TIERS],
  Active: true,
})
const submitting = ref(false)

watch(
  () => props.ruleData,
  (r) => {
    form.value = r
      ? {
          ID: r.ID,
          FragmentTypeID: r.FragmentTypeID,
          RewardName: r.RewardName,
          RewardImage: r.RewardImage || '',
          Tiers: parseTiers(r.Tiers),
          Active: r.Active,
        }
      : {
          ID: 0,
          FragmentTypeID: 0,
          RewardName: '',
          RewardImage: '',
          Tiers: [...DEFAULT_TIERS],
          Active: true,
        }
  },
  { immediate: true },
)

async function onFileChange(e: Event) {
  const url = await handleChange(e)
  if (url) form.value.RewardImage = url
}

async function handleSubmit() {
  if (!form.value.FragmentTypeID || !form.value.RewardName.trim()) {
    toast.warning('请填写完整')
    return
  }
  if (form.value.Tiers.length === 0) {
    toast.warning('至少一个档位')
    return
  }
  if (form.value.Tiers.some((t) => t.cost <= 0 || t.amount <= 0)) {
    toast.warning('档位的碎片数和券张数必须大于 0')
    return
  }
  if (submitting.value) return
  submitting.value = true
  try {
    const payload = {
      FragmentTypeID: form.value.FragmentTypeID,
      RewardName: form.value.RewardName.trim(),
      RewardImage: form.value.RewardImage,
      Tiers: form.value.Tiers,
      Active: form.value.Active,
    }
    if (form.value.ID) {
      await updateRedemptionRule(form.value.ID, payload)
    } else {
      await createRedemptionRule(payload)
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
