<template>
  <div class="bg-white rounded-2xl shadow-sm border border-gray-100 p-6">
    <div class="flex items-center justify-between mb-4">
      <h2 class="text-lg font-bold">🎁 兑换规则</h2>
      <div class="flex gap-2">
        <button
          class="px-3 py-1.5 rounded-lg bg-purple-50 text-purple-600 text-sm font-medium hover:bg-purple-100"
          @click="emit('open-award')"
        >
          🎫 发券
        </button>
        <button
          class="px-4 py-2 rounded-xl bg-purple-600 text-white text-sm font-medium hover:bg-purple-700"
          @click="emit('open-modal')"
        >
          ➕ 新建兑换
        </button>
      </div>
    </div>
    <div v-if="rules.length === 0" class="text-center py-6 text-gray-400 text-sm">暂无兑换规则</div>
    <div v-else class="space-y-2">
      <div
        v-for="r in rules"
        :key="r.ID"
        class="flex items-center gap-3 p-3 border border-gray-100 rounded-xl"
      >
        <div
          class="w-10 h-10 rounded-lg flex items-center justify-center overflow-hidden flex-shrink-0 bg-orange-50"
        >
          <RewardIcon :image-url="r.RewardImage" emoji="🎫" size="md" />
        </div>
        <div class="flex-1 min-w-0">
          <div class="text-sm">
            <span class="font-medium">{{ r.RewardName }}</span>
            <span class="text-gray-400 mx-2">·</span>
            <span class="inline-flex items-center gap-1 text-purple-600">
              <RewardIcon
                :image-url="getTypeById(r.FragmentTypeID)?.IconURL"
                :emoji="getTypeById(r.FragmentTypeID)?.Icon"
                size="xs"
              />
              {{ getTypeName(r.FragmentTypeID) }}
            </span>
          </div>
          <div class="text-xs text-gray-500 mt-0.5">
            {{ formatTiers(parseTiers(r.Tiers), 'settings') }}
          </div>
        </div>
        <button class="text-xs text-purple-600 px-2" @click="emit('open-modal', r)">✏️</button>
        <button
          :disabled="deletingId === r.ID"
          class="text-xs text-red-500 px-2 disabled:opacity-50"
          @click="handleDelete(r)"
        >
          {{ deletingId === r.ID ? '...' : '🗑️' }}
        </button>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref } from 'vue'
import RewardIcon from '@/components/business/RewardIcon.vue'
import { deleteRedemptionRule, type RedemptionRule } from '@/api/credit'
import type { FragmentType } from '@/api/fragment'
import { formatTiers, parseTiers } from '@/utils/format'
import { toast } from '@/composables/useToast'

const props = defineProps<{
  rules: RedemptionRule[]
  types: FragmentType[]
}>()
const emit = defineEmits<{
  (e: 'open-modal', r?: RedemptionRule): void
  (e: 'open-award'): void
  (e: 'changed'): void
}>()

const deletingId = ref<number | null>(null)

function getTypeById(id: number): FragmentType | null {
  return props.types.find((t) => t.ID === id) || null
}

function getTypeName(id: number): string {
  return getTypeById(id)?.Name || '未知碎片'
}

async function handleDelete(r: RedemptionRule) {
  if (deletingId.value !== null) return
  if (!confirm(`确定删除兑换规则「${r.RewardName}」吗？`)) return
  deletingId.value = r.ID
  try {
    await deleteRedemptionRule(r.ID)
    toast.success('已删除')
    emit('changed')
  } catch (e: any) {
    toast.error('删除失败：' + (e.message || '未知错误'))
  } finally {
    deletingId.value = null
  }
}
</script>
