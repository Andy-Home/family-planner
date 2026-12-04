<template>
  <Modal
    :model-value="modelValue"
    title="🎫 手动发券"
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
          券类型 <span class="text-red-500">*</span>
        </label>
        <select
          v-model.number="form.RuleID"
          class="w-full rounded-xl border-gray-200 p-2.5 text-sm"
        >
          <option :value="0">➕ 自定义券</option>
          <option v-for="r in activeRules" :key="r.ID" :value="r.ID">
            {{ r.RewardName }}
          </option>
        </select>
      </div>

      <template v-if="form.RuleID === 0">
        <div>
          <label class="block text-sm font-medium text-gray-700 mb-1">
            券名 <span class="text-red-500">*</span>
          </label>
          <input
            v-model="form.RewardName"
            type="text"
            placeholder="如：游乐场券"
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
                {{ uploading ? '上传中...' : '📷 上传图片' }}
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
      </template>

      <div v-else class="flex items-center gap-3 p-3 bg-gray-50 rounded-xl">
        <div
          class="w-12 h-12 rounded-lg flex items-center justify-center overflow-hidden flex-shrink-0 bg-orange-50"
        >
          <RewardIcon :image-url="selectedRule?.RewardImage" emoji="🎫" size="lg" />
        </div>
        <div class="flex-1">
          <div class="text-sm font-medium">{{ selectedRule?.RewardName }}</div>
          <div v-if="selectedRule?.Tiers" class="text-xs text-gray-400">
            {{ formatTiers(parseTiers(selectedRule!.Tiers), 'settings') }}
          </div>
        </div>
      </div>

      <div>
        <label class="block text-sm font-medium text-gray-700 mb-1">
          数量 <span class="text-red-500">*</span>
        </label>
        <input
          v-model.number="form.Count"
          type="number"
          min="1"
          max="50"
          class="w-full rounded-xl border-gray-200 p-2.5 text-sm"
        />
      </div>

      <div>
        <label class="block text-sm font-medium text-gray-700 mb-1">备注</label>
        <input
          v-model="form.Note"
          type="text"
          placeholder="例如：周末奖励"
          class="w-full rounded-xl border-gray-200 p-2.5 text-sm"
        />
      </div>
    </div>
  </Modal>
</template>

<script setup lang="ts">
import { ref, computed, watch } from 'vue'
import Modal from '@/components/ui/Modal.vue'
import RewardIcon from '@/components/business/RewardIcon.vue'
import { awardCredit, type RedemptionRule } from '@/api/credit'
import type { User } from '@/api/auth'
import { formatTiers, parseTiers } from '@/utils/format'
import { toast } from '@/composables/useToast'
import { useRewardImageUpload } from '@/composables/useRewardImageUpload'

const props = defineProps<{
  modelValue: boolean
  rules: RedemptionRule[]
  childUsers: User[]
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

const activeRules = computed(() => props.rules.filter((r) => r.Active))
const selectedRule = computed(() => props.rules.find((r) => r.ID === form.value.RuleID) || null)

const form = ref({
  ChildUserID: 0,
  RuleID: 0,
  RewardName: '',
  RewardImage: '',
  Count: 1,
  Note: '',
})
const submitting = ref(false)

watch(
  () => props.modelValue,
  (v) => {
    if (v) {
      // 只有一个活跃规则时自动选中
      const active = props.rules.filter((r) => r.Active)
      form.value = {
        ChildUserID: 0,
        RuleID: active.length === 1 ? active[0].ID : 0,
        RewardName: '',
        RewardImage: '',
        Count: 1,
        Note: '',
      }
    }
  },
)

async function onFileChange(e: Event) {
  const url = await handleChange(e)
  if (url) form.value.RewardImage = url
}

async function handleSubmit() {
  if (!form.value.ChildUserID) {
    toast.warning('请选择孩子')
    return
  }
  if (form.value.RuleID === 0 && !form.value.RewardName.trim()) {
    toast.warning('请填写券名')
    return
  }
  if (form.value.Count <= 0) {
    toast.warning('数量必须大于 0')
    return
  }
  if (submitting.value) return
  submitting.value = true
  try {
    const payload: any = {
      ChildUserID: form.value.ChildUserID,
      Count: form.value.Count,
      Note: form.value.Note,
    }
    if (form.value.RuleID > 0) {
      payload.RuleID = form.value.RuleID
    } else {
      payload.RewardName = form.value.RewardName.trim()
      payload.RewardImage = form.value.RewardImage
    }
    const res = await awardCredit(payload)
    const childName =
      props.childUsers.find((u) => u.ID === form.value.ChildUserID)?.DisplayName || ''
    toast.success(`已给 ${childName} 发放 ${res.Count} 张券`)
    emit('update:modelValue', false)
    emit('success')
  } catch (e: any) {
    toast.error('发放失败：' + (e.message || '未知错误'))
  } finally {
    submitting.value = false
  }
}
</script>
