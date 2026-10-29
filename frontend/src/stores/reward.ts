import { defineStore } from 'pinia'
import { ref } from 'vue'
import { getPointsBalance, getPointsLogs, getFamilySettings } from '@/api/point'
import { getFragmentBalances, listFragmentTypes, listFragmentRules } from '@/api/fragment'
import type { FragmentBalance, FragmentType, FragmentRule } from '@/api/fragment'
import {
  listCredits,
  getCreditStatusCount,
  listRedemptionRules,
  type CreditStatus,
} from '@/api/credit'
import type { RewardPointLog } from '@/api/point'
import type { RewardCredit, RedemptionRule, StatusCount } from '@/api/credit'

export const useRewardStore = defineStore('reward', () => {
  const balance = ref(0)
  const logs = ref<RewardPointLog[]>([])
  const defaultPoints = ref(1)

  const fragmentBalances = ref<FragmentBalance[]>([])
  const fragmentTypes = ref<FragmentType[]>([])
  const fragmentRules = ref<FragmentRule[]>([])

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
    credits.value = await listCredits(childUserId, status as 'all' | CreditStatus)
  }

  const loadCreditCounts = async (childUserId: number) => {
    creditCounts.value = await getCreditStatusCount(childUserId)
  }

  const loadRedemptionRules = async () => {
    redemptionRules.value = await listRedemptionRules()
  }

  const loadFragmentRules = async () => {
    fragmentRules.value = await listFragmentRules()
  }

  // 根据模板 ID 返回会掉落的碎片描述
  function describeFragmentsForTemplate(templateId: number): string {
    if (!templateId) return ''
    const rules = fragmentRules.value.filter((r) => r.TodoTemplateID === templateId)
    if (rules.length === 0) return ''
    return rules
      .map((r) => {
        const type = fragmentTypes.value.find((t) => t.ID === r.FragmentTypeID)
        const icon = type?.Icon || '💎'
        const name = type?.Name || '碎片'
        return `+${r.AmountPerCompletion} ${icon}${name}`
      })
      .join(' ')
  }

  // 一次性加载奖励池
  const loadRewardOverview = async (childUserId: number) => {
    await Promise.all([
      loadBalance(childUserId),
      loadFragmentBalances(childUserId),
      loadFragmentTypes(),
      loadFragmentRules(),
      loadCreditCounts(childUserId),
      loadRedemptionRules(),
      loadCredits(childUserId, 'all'),
    ])
  }

  return {
    balance,
    logs,
    defaultPoints,
    fragmentBalances,
    fragmentTypes,
    fragmentRules,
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
    loadFragmentRules,
    describeFragmentsForTemplate,
  }
})
