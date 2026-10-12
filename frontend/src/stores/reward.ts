import { defineStore } from 'pinia'
import { ref } from 'vue'
import {
  getPointsBalance,
  getPointsLogs,
  getFamilySettings,
} from '@/api/point'
import {
  getFragmentBalances,
  listFragmentTypes,
} from '@/api/fragment'
import {
  listCredits,
  getCreditStatusCount,
  listRedemptionRules,
} from '@/api/credit'
import type { RewardPointLog } from '@/api/point'
import type { FragmentBalance, FragmentType } from '@/api/fragment'
import type { RewardCredit, RedemptionRule, StatusCount } from '@/api/credit'

export const useRewardStore = defineStore('reward', () => {
  const balance = ref(0)
  const logs = ref<RewardPointLog[]>([])
  const defaultPoints = ref(1)

  const fragmentBalances = ref<FragmentBalance[]>([])
  const fragmentTypes = ref<FragmentType[]>([])

  const credits = ref<RewardCredit[]>([])
  const creditCounts = ref<StatusCount>({ available: 0, used: 0, confirmed: 0 })
  const redemptionRules = ref<RedemptionRule[]>([])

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

  const loadCredits = async (childUserId: number, status = 'all') => {
    credits.value = await listCredits(childUserId, status)
  }

  const loadCreditCounts = async (childUserId: number) => {
    creditCounts.value = await getCreditStatusCount(childUserId)
  }

  const loadRedemptionRules = async () => {
    redemptionRules.value = await listRedemptionRules()
  }

  // 一次性加载奖励池
  const loadRewardOverview = async (childUserId: number) => {
    await Promise.all([
      loadBalance(childUserId),
      loadFragmentBalances(childUserId),
      loadFragmentTypes(),
      loadCreditCounts(childUserId),
      loadRedemptionRules(),
    ])
  }

  return {
    balance,
    logs,
    defaultPoints,
    fragmentBalances,
    fragmentTypes,
    credits,
    creditCounts,
    redemptionRules,
    loadBalance,
    loadLogs,
    loadSettings,
    loadFragmentBalances,
    loadFragmentTypes,
    loadCredits,
    loadCreditCounts,
    loadRedemptionRules,
    loadRewardOverview,
  }
})