<template>
  <div class="max-w-4xl mx-auto p-4 space-y-4">
    <div class="flex items-center justify-between">
      <div class="flex items-center gap-2 text-sm text-gray-500">
        <router-link to="/pet" class="hover:text-purple-600">🐱 我的宠物</router-link>
        <span>/</span>
        <span class="text-gray-700 font-medium">🛒 装饰商店</span>
      </div>
      <PetPointsBadge />
    </div>
    <!-- 分类筛选 -->
    <div class="flex gap-2 flex-wrap">
      <button
        v-for="c in categories"
        :key="c.value"
        :class="[
          'px-3 py-1.5 rounded-lg text-sm font-medium transition',
          selectedCategory === c.value
            ? 'bg-purple-600 text-white'
            : 'bg-gray-100 text-gray-600 hover:bg-gray-200',
        ]"
        @click="selectedCategory = c.value"
      >
        {{ c.label }}
      </button>
    </div>

    <!-- 装饰列表 -->
    <div class="grid grid-cols-2 sm:grid-cols-3 lg:grid-cols-4 gap-3">
      <div
        v-for="d in filteredDecorations"
        :key="d.ID"
        class="bg-white rounded-2xl p-3 border border-gray-100 hover:shadow-md transition"
      >
        <div class="relative">
          <img
            v-if="getDecorationUrl(d.ImageURL)"
            :src="getDecorationUrl(d.ImageURL)"
            class="w-full aspect-square object-contain"
          />
          <div
            v-else
            class="w-full aspect-square flex items-center justify-center bg-gray-50 text-3xl"
          >
            🎨
          </div>
          <span
            v-if="d.Owned"
            class="absolute top-1 right-1 text-[10px] px-1.5 py-0.5 rounded-full bg-green-100 text-green-600"
          >
            已拥有
          </span>
        </div>
        <div class="mt-2 text-sm font-medium text-center truncate">{{ d.Name }}</div>
        <div class="text-xs text-gray-400 text-center">Lv.{{ d.UnlockLevel }} 解锁</div>
        <button
          v-if="!d.Owned"
          :disabled="buyingId === d.ID || rewardStore.balance < d.UnlockCost"
          class="mt-2 w-full py-1.5 rounded-lg text-xs font-medium bg-purple-600 text-white hover:bg-purple-700 disabled:opacity-50"
          @click="handleBuy(d)"
        >
          {{ buyingId === d.ID ? '购买中...' : `${d.UnlockCost} 积分` }}
        </button>
        <div v-else class="mt-2 text-center text-xs text-gray-400 py-1.5">✅ 已拥有</div>
      </div>
    </div>

    <div v-if="filteredDecorations.length === 0" class="text-center py-12 text-gray-400">
      这个分类下还没有装饰
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'
import { listDecorations, buyDecoration, type PetDecoration } from '@/api/pet'
import { toast } from '@/composables/useToast'
import { useAuthStore } from '@/stores/auth'
import { useRewardStore } from '@/stores/reward'
import { getDecorationUrl } from './assets/decorations'

const auth = useAuthStore()
const rewardStore = useRewardStore()

const decorations = ref<PetDecoration[]>([])
const selectedCategory = ref<string>('all')
const buyingId = ref<number | null>(null)

const categories = [
  { value: 'all', label: '全部' },
  { value: 'hat', label: '🎩 帽子' },
  { value: 'glasses', label: '👓 眼镜' },
  { value: 'scarf', label: '🧣 围巾' },
  { value: 'handheld', label: '🎁 手持' },
  { value: 'background', label: '🖼️ 背景' },
]

const filteredDecorations = computed(() => {
  if (selectedCategory.value === 'all') return decorations.value
  return decorations.value.filter((d) => d.Category === selectedCategory.value)
})

async function loadDecorations() {
  decorations.value = await listDecorations()
}

async function handleBuy(d: PetDecoration) {
  if (buyingId.value !== null) return
  if (!confirm(`确定花 ${d.UnlockCost} 积分购买「${d.Name}」吗？`)) return
  buyingId.value = d.ID
  try {
    await buyDecoration(d.ID)
    if (auth.user?.ID) {
      await rewardStore.loadBalance(auth.user.ID)
    }
    toast.success('购买成功！')
    await loadDecorations()
  } catch (e: any) {
    toast.error(e.message || '购买失败')
  } finally {
    buyingId.value = null
  }
}

onMounted(loadDecorations)
</script>
