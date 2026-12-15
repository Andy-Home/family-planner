<template>
  <div class="max-w-2xl mx-auto p-4 space-y-4">
    <!-- ⭐ 顶部：标题 + 积分徽章 -->
    <div class="flex items-center justify-between">
      <h1 class="text-xl font-bold">🐱 我的宠物</h1>
      <PetPointsBadge />
    </div>

    <!-- 加载中 -->
    <div v-if="store.loading" class="text-center py-12 text-gray-400">加载中...</div>

    <!-- 未领养 -->
    <div v-else-if="!store.hasPet" class="space-y-4">
      <div class="text-center py-8">
        <h2 class="text-2xl font-bold mb-2">选择你的宠物</h2>
        <p class="text-sm text-gray-500">领养一只宠物，陪伴你的家庭成长</p>
      </div>

      <div class="grid grid-cols-1 gap-4">
        <div
          v-for="s in speciesList"
          :key="s.ID"
          class="bg-white rounded-2xl p-6 border-2 border-purple-100 hover:border-purple-400 cursor-pointer transition"
          @click="handleAdopt(s)"
        >
          <img
            v-if="getThumbUrl(s.ThumbnailURL)"
            :src="getThumbUrl(s.ThumbnailURL)"
            class="w-32 h-32 mx-auto mb-3 object-contain"
          />
          <div v-else class="w-32 h-32 mx-auto mb-3 flex items-center justify-center text-7xl">
            {{ s.FallbackEmoji }}
          </div>
          <div class="text-lg font-bold text-center">{{ s.Name }}</div>
          <div class="text-sm text-gray-500 text-center">{{ s.Description }}</div>
          <div class="text-center text-purple-600 font-bold mt-3">
            {{ s.UnlockCost === 0 ? '免费领养' : `需要 ${s.UnlockCost} 积分` }}
          </div>
        </div>
      </div>
    </div>

    <!-- 已领养 -->
    <div v-else class="space-y-4">
      <!-- 顶部信息 -->
      <div class="flex items-center justify-between">
        <div>
          <div class="text-2xl font-bold">{{ store.serverPet?.Name }}</div>
          <div class="text-sm text-gray-500">
            Lv.{{ store.serverPet?.Level }} · {{ store.species?.Name }}
          </div>
        </div>
        <router-link
          to="/pet/shop"
          class="px-4 py-2 rounded-xl bg-purple-50 text-purple-600 text-sm font-medium"
        >
          🛒 商店
        </router-link>
      </div>

      <!-- 宠物展示 -->
      <div class="bg-gradient-to-b from-purple-50 to-white rounded-2xl p-6">
        <PetAnimationView
          :current-image="currentImage"
          :equipment="store.equipment"
          :slot-positions="slotPositions"
          :fallback-emoji="store.species?.FallbackEmoji || '🐱'"
          :size="240"
        />

        <!-- 状态条 -->
        <div class="mt-4">
          <PetStatusBars
            :hunger="store.serverPet?.Hunger || 0"
            :mood="store.serverPet?.Mood || 0"
            :exp-percent="store.levelProgress"
            :exp-text="`${store.serverPet?.Exp || 0}/${store.serverPet?.ExpToNext || 100}`"
          />
        </div>

        <!-- 操作按钮 -->
        <div class="flex gap-3 mt-4">
          <button
            :disabled="feeding || (store.serverPet?.Hunger || 0) >= 100 || rewardStore.balance < 5"
            class="flex-1 py-3 rounded-xl bg-orange-500 text-white font-medium disabled:opacity-50"
            @click="handleFeed"
          >
            {{ feeding ? '喂食中...' : '🍖 喂食 (5 积分)' }}
          </button>
          <button
            :disabled="playing || onCooldown"
            class="flex-1 py-3 rounded-xl bg-pink-500 text-white font-medium disabled:opacity-50"
            @click="handlePlay"
          >
            {{ playing ? '玩耍中...' : `🎾 玩耍 ${cooldownText}` }}
          </button>
          <router-link
            to="/pet/dress-up"
            class="flex-1 py-3 rounded-xl bg-purple-500 text-white font-medium text-center"
          >
            👗 装扮
          </router-link>
        </div>
      </div>

      <!-- 动态日志 -->
      <div v-if="logs.length > 0" class="bg-white rounded-2xl p-4">
        <h3 class="font-bold mb-3">最近动态</h3>
        <div class="space-y-2 max-h-60 overflow-y-auto">
          <div
            v-for="log in logs"
            :key="log.ID"
            class="flex items-center justify-between text-sm py-1"
          >
            <span class="text-gray-600">{{ log.Note || log.ActionType }}</span>
            <span class="text-xs text-gray-400">{{ formatTime(log.CreatedAt) }}</span>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import PetPointsBadge from './components/PetPointsBadge.vue'
import { ref, computed, onMounted, onUnmounted } from 'vue'
import { usePetStore } from './stores/petStore'
import { listSpecies, getPetLogs, type PetSpecies, type PetActionLog } from '@/api/pet'
import { usePetAnimation } from './composables/usePetAnimation'
import PetAnimationView from './components/PetAnimationView.vue'
import PetStatusBars from './components/PetStatusBars.vue'
import { toast } from '@/composables/useToast'
import { useAuthStore } from '@/stores/auth'
import { useRewardStore } from '@/stores/reward'
import { getThumbUrl } from './assets/thumbs'

const auth = useAuthStore()
const rewardStore = useRewardStore()
const store = usePetStore()

const speciesList = ref<PetSpecies[]>([])
const logs = ref<PetActionLog[]>([])
const feeding = ref(false)
const playing = ref(false)
const cooldownTick = ref(0) // 用于触发 cooldown 重新计算

const { currentImage, playAction } = usePetAnimation()

const slotPositions = computed(() => {
  if (!store.species?.SlotPositions) return {}
  try {
    return JSON.parse(store.species.SlotPositions)
  } catch {
    return {}
  }
})

const onCooldown = computed(() => {
  // 触发 cooldownTick 变化时重新计算
  void cooldownTick.value
  if (!store.serverPet?.LastPlayedAt) return false
  const elapsed = Date.now() - new Date(store.serverPet.LastPlayedAt).getTime()
  return elapsed < 60 * 60 * 1000
})

const cooldownText = computed(() => {
  if (!onCooldown.value || !store.serverPet?.LastPlayedAt) return ''
  const elapsed = Date.now() - new Date(store.serverPet.LastPlayedAt).getTime()
  const remainMin = Math.ceil((60 * 60 * 1000 - elapsed) / 60000)
  return `(${remainMin}分)`
})

async function loadAll() {
  await store.loadPet()
  if (store.hasPet && store.serverPet) {
    logs.value = await getPetLogs(store.serverPet.ID).catch(() => [])
  }
}

async function handleAdopt(s: PetSpecies) {
  const name = prompt('给宠物起个名字：', s.Name)
  if (!name) return
  try {
    await store.adopt(s.ID, name)
    toast.success(`欢迎 ${name} 加入家庭！`)
    await loadAll()
  } catch (e: any) {
    toast.error(e.message || '领养失败')
  }
}

async function handleFeed() {
  if (feeding.value) return
  feeding.value = true
  try {
    playAction('eat')
    await store.feed()
    // ⭐ 刷新积分
    if (auth.user?.ID) {
      await rewardStore.loadBalance(auth.user.ID)
    }
    toast.success('喂食成功 +20 饥饿')
    setTimeout(() => playAction('idle'), 1500)
    await loadAll()
  } catch (e: any) {
    playAction('idle')
    toast.error(e.message || '喂食失败')
  } finally {
    feeding.value = false
  }
}

async function handlePlay() {
  if (playing.value) return
  playing.value = true
  try {
    playAction('jump')
    await store.play()
    toast.success('玩耍成功 +15 心情 +5 经验')
    setTimeout(() => playAction('idle'), 1500)
    await loadAll()
  } catch (e: any) {
    playAction('idle')
    toast.error(e.message || '玩耍失败')
  } finally {
    playing.value = false
  }
}

function formatTime(s: string) {
  return new Date(s).toLocaleString('zh-CN', {
    month: 'numeric',
    day: 'numeric',
    hour: '2-digit',
    minute: '2-digit',
  })
}

let ticker: number | null = null

onMounted(async () => {
  await store.loadPet()
  if (!store.hasPet) {
    speciesList.value = await listSpecies()
  } else {
    await loadAll()
  }
  // 每分钟刷新 cooldown 显示
  ticker = window.setInterval(() => {
    cooldownTick.value++
  }, 60000)
})

onUnmounted(() => {
  if (ticker) clearInterval(ticker)
})
</script>
