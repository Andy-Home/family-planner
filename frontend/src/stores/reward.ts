import { defineStore } from 'pinia'
import { ref } from 'vue'
import { getPointsBalance, getPointsLogs, getFamilySettings } from '@/api/point'
import { getFragmentBalances, listFragmentTypes } from '@/api/fragment'
import type { RewardPointLog } from '@/api/point'
import type { FragmentBalance, FragmentType } from '@/api/fragment'

export const useRewardStore = defineStore('reward', () => {
  const balance = ref(0)
  const logs = ref<RewardPointLog[]>([])
  const defaultPoints = ref(1)

  const fragmentBalances = ref<FragmentBalance[]>([])
  const fragmentTypes = ref<FragmentType[]>([])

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

  const loadFragmentBalances = async (childUserId: number) => {
    fragmentBalances.value = await getFragmentBalances(childUserId)
  }

  const loadFragmentTypes = async () => {
    fragmentTypes.value = await listFragmentTypes()
  }

  // 一次性加载奖励池相关
  const loadRewardOverview = async (childUserId: number) => {
    await Promise.all([
      loadBalance(childUserId),
      loadFragmentBalances(childUserId),
      loadFragmentTypes(),
    ])
  }

  return {
    balance,
    logs,
    defaultPoints,
    fragmentBalances,
    fragmentTypes,
    loadBalance,
    loadLogs,
    loadSettings,
    loadFragmentBalances,
    loadFragmentTypes,
    loadRewardOverview,
  }
})