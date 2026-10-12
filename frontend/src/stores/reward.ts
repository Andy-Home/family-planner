import { defineStore } from 'pinia'
import { ref } from 'vue'
import { getPointsBalance, getPointsLogs, getFamilySettings } from '@/api/point'
import type { RewardPointLog } from '@/api/point'

export const useRewardStore = defineStore('reward', () => {
  const balance = ref(0)
  const logs = ref<RewardPointLog[]>([])
  const defaultPoints = ref(1)

  const loadBalance = async (childUserId: number) => {
    const res = await getPointsBalance(childUserId)
    balance.value = res.Balance
  }

  const loadLogs = async (childUserId: number, limit = 50) => {
    logs.value = await getPointsLogs(childUserId, limit)
  }

  const loadSettings = async () => {
    const res = await getFamilySettings()
    defaultPoints.value = res.DefaultPointsPerTodo
  }

  return { balance, logs, defaultPoints, loadBalance, loadLogs, loadSettings }
})