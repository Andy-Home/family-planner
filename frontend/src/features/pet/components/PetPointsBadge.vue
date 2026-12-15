<template>
  <div class="flex items-center gap-2 px-3 py-1.5 rounded-full bg-purple-50 text-purple-700">
    <span class="text-sm">💰</span>
    <span class="font-bold text-sm">{{ rewardStore.balance }}</span>
    <span class="text-xs text-purple-500">积分</span>
  </div>
</template>

<script setup lang="ts">
import { onMounted } from 'vue'
import { useRewardStore } from '@/stores/reward'
import { useAuthStore } from '@/stores/auth'

const rewardStore = useRewardStore()
const auth = useAuthStore()

const loadBalance = () => {
  if (auth.user?.ID) {
    rewardStore.loadBalance(auth.user.ID)
  }
}

onMounted(loadBalance)
</script>
