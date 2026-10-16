<template>
  <div class="w-full max-w-4xl mx-auto space-y-4">
    <!-- 面包屑 -->
    <div class="flex items-center gap-2 text-sm text-gray-500">
      <router-link to="/" class="hover:text-purple-600">🏠 首页</router-link>
      <span>/</span>
      <router-link to="/todos" class="hover:text-purple-600">📝 待办事项</router-link>
      <span>/</span>
      <span class="text-gray-700 font-medium">🏆 奖励池</span>
    </div>

    <!-- 三个 Tab -->
    <div class="bg-white rounded-2xl shadow-md border border-gray-100 p-2 flex items-center gap-2">
      <button @click="tab = 'points'" :class="[
        'flex-1 py-2.5 rounded-xl font-medium text-sm transition',
        tab === 'points' ? 'bg-purple-600 text-white shadow' : 'text-gray-600 hover:bg-gray-100',
      ]">
        🏆 积分
      </button>
      <button @click="tab = 'fragments'" :class="[
        'flex-1 py-2.5 rounded-xl font-medium text-sm transition',
        tab === 'fragments' ? 'bg-purple-600 text-white shadow' : 'text-gray-600 hover:bg-gray-100',
      ]">
        💎 碎片
      </button>
      <button @click="tab = 'credits'" :class="[
        'flex-1 py-2.5 rounded-xl font-medium text-sm transition',
        tab === 'credits' ? 'bg-purple-600 text-white shadow' : 'text-gray-600 hover:bg-gray-100',
      ]">
        🎫 券
      </button>
    </div>

    <!-- 积分 Tab -->
    <div v-if="tab === 'points'" class="space-y-4">
      <div class="bg-white rounded-2xl shadow-sm border border-gray-100 p-6 text-center">
        <div class="text-xs text-gray-500 mb-2">当前总积分</div>
        <div class="text-5xl font-bold text-purple-600">{{ rewardStore.balance }}</div>
      </div>

      <div class="bg-white rounded-2xl shadow-sm border border-gray-100 p-4">
        <h3 class="font-bold mb-3">积分流水</h3>
        <div v-if="rewardStore.logs.length === 0" class="text-center py-12 text-gray-400">
          <div class="text-5xl mb-3">🌟</div>
          <div class="text-sm">还没有积分记录</div>
          <div class="text-xs mt-1 text-gray-300">完成待办就能获得积分</div>
        </div>
        <div v-else class="space-y-1.5">
          <div v-for="log in rewardStore.logs" :key="log.ID"
            class="flex items-center gap-3 py-2 border-b border-gray-50 last:border-0">
            <div class="flex-1 min-w-0">
              <div class="text-sm text-gray-800 truncate">{{ log.Title }}</div>
              <div class="text-xs text-gray-400">{{ formatDateTime(log.CreatedAt) }}</div>
            </div>
            <div class="text-sm font-semibold text-purple-600">+{{ log.Points }}</div>
          </div>
        </div>
      </div>
    </div>

    <!-- 碎片 Tab -->
    <div v-if="tab === 'fragments'" class="space-y-4">
      <div class="bg-white rounded-2xl shadow-sm border border-gray-100 p-4">
        <h3 class="font-bold mb-3">碎片余额</h3>
        <div v-if="rewardStore.fragmentBalances.length === 0" class="text-center py-12 text-gray-400">
          <div class="text-5xl mb-3">💎</div>
          <div class="text-sm">还没有碎片</div>
          <div class="text-xs mt-1 text-gray-300">完成特定任务可以收集碎片</div>
        </div>
        <div v-else class="space-y-2">
          <div v-for="f in rewardStore.fragmentBalances" :key="f.TypeID"
            class="flex items-center gap-3 p-3 border border-gray-100 rounded-xl">
            <div class="w-12 h-12 rounded-full flex items-center justify-center overflow-hidden flex-shrink-0"
              :style="f.IconURL ? {} : { backgroundColor: (f.Color || '#7c3aed') + '20' }">
              <RewardIcon :image-url="f.IconURL" :emoji="f.Icon" size="lg" />
            </div>
            <div class="flex-1">
              <div class="font-medium text-gray-800">{{ f.Name }}</div>
              <div class="text-xs text-gray-400">余额</div>
            </div>
            <div class="text-2xl font-bold" :style="{ color: f.Color || '#7c3aed' }">
              {{ f.Amount }}
            </div>
          </div>
        </div>
      </div>

      <!-- 可兑换的规则 -->
      <div v-for="rule in availableRules" :key="rule.ID"
        class="bg-gradient-to-br from-purple-50 to-pink-50 rounded-2xl shadow-sm border border-purple-100 p-5">
        <div class="flex items-center justify-between mb-3">
          <div>
            <div class="font-bold text-gray-800">🎁 {{ rule.RewardName }}</div>
            <div class="text-xs text-gray-500 mt-1">
              消耗 {{ getFragmentName(rule.FragmentTypeID) }}：
              {{ formatTiers(rule.Tiers) }}
            </div>
          </div>
        </div>
        <button @click="handleRedeem(rule)" :disabled="!canRedeem(rule)"
          class="w-full py-2 rounded-xl font-medium transition bg-purple-600 text-white hover:bg-purple-700 shadow-md disabled:opacity-50 disabled:cursor-not-allowed">
          {{ canRedeem(rule) ? '立即兑换' : '碎片不足' }}
        </button>
      </div>
    </div>

    <!-- 券 Tab -->
    <div v-if="tab === 'credits'" class="space-y-4">
      <div class="grid grid-cols-3 gap-3">
        <div class="bg-white rounded-xl shadow p-4 text-center">
          <div class="text-2xl font-bold text-orange-500">{{ rewardStore.creditCounts.available }}</div>
          <div class="text-xs text-gray-500">待使用</div>
        </div>
        <div class="bg-white rounded-xl shadow p-4 text-center">
          <div class="text-2xl font-bold text-blue-500">{{ rewardStore.creditCounts.used }}</div>
          <div class="text-xs text-gray-500">待核销</div>
        </div>
        <div class="bg-white rounded-xl shadow p-4 text-center">
          <div class="text-2xl font-bold text-green-500">{{ rewardStore.creditCounts.confirmed }}</div>
          <div class="text-xs text-gray-500">已核销</div>
        </div>
      </div>

      <div class="bg-white rounded-2xl shadow-sm border border-gray-100 p-4">
        <div class="flex gap-2 mb-3">
          <button v-for="s in statusTabs" :key="s.value" @click="switchCreditStatus(s.value)" :class="[
            'px-3 py-1.5 rounded-lg text-sm font-medium transition',
            creditStatus === s.value ? 'bg-purple-600 text-white' : 'bg-gray-100 text-gray-600 hover:bg-gray-200',
          ]">
            {{ s.label }}
          </button>
        </div>

        <div v-if="rewardStore.credits.length === 0" class="text-center py-12 text-gray-400">
          <div class="text-5xl mb-3">🎫</div>
          <div class="text-sm">还没有券</div>
          <div class="text-xs mt-1 text-gray-300">收集碎片可以兑换券</div>
        </div>
        <div v-else class="space-y-2">
          <div v-for="c in rewardStore.credits" :key="c.ID"
            class="flex items-center gap-3 p-3 border border-gray-100 rounded-xl">
            <div
              class="w-12 h-12 rounded-lg flex items-center justify-center overflow-hidden flex-shrink-0 bg-orange-50">
              <RewardIcon :image-url="c.RewardImage" emoji="🎫" size="lg" />
            </div>
            <div class="flex-1">
              <div class="font-medium text-gray-800">{{ c.RewardName }}</div>
              <div class="text-xs text-gray-400">
                {{ c.Status === 'available' ? '待使用' : c.Status === 'used' ? '待家长核销' : '已核销' }}
                <span v-if="c.IssuedAt"> · {{ formatDateTime(c.IssuedAt) }}</span>
              </div>
            </div>
            <button v-if="c.Status === 'available' && canUseCredit" @click="handleUseCredit(c)"
              class="px-3 py-1.5 rounded-lg text-xs font-medium bg-purple-600 text-white hover:bg-purple-700 transition">
              使用
            </button>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'
import { useAuthStore } from '@/stores/auth'
import { useRewardStore } from '@/stores/reward'
import { redeem, useCredit, type RedemptionRule } from '@/api/credit'
import { toast } from '@/composables/useToast'
import RewardIcon from '@/components/RewardIcon.vue'

const auth = useAuthStore()
const rewardStore = useRewardStore()

const tab = ref<'points' | 'fragments' | 'credits'>('points')
const creditStatus = ref<'all' | 'available' | 'used' | 'confirmed'>('all')

const statusTabs = [
  { value: 'all', label: '全部' },
  { value: 'available', label: '待使用' },
  { value: 'used', label: '待核销' },
  { value: 'confirmed', label: '已核销' },
]

const currentUserId = computed(() => auth.user?.ID || 0)
const canUseCredit = computed(() => auth.hasPermission('reward:redeem'))

const availableRules = computed(() => {
  return rewardStore.redemptionRules.filter(r => r.Active)
})

function getFragmentName(typeId: number): string {
  const t = rewardStore.fragmentTypes.find(t => t.ID === typeId)
  return t ? t.Name : '碎片'
}

function formatTiers(tiersJSON: string): string {
  try {
    const tiers = JSON.parse(tiersJSON) as { cost: number; amount: number }[]
    return tiers.map(t => `${t.cost} 个换 ${t.amount} 张`).join('，')
  } catch {
    return ''
  }
}

function getFragmentBalance(typeId: number): number {
  const f = rewardStore.fragmentBalances.find(f => f.TypeID === typeId)
  return f ? f.Amount : 0
}

function canRedeem(rule: RedemptionRule): boolean {
  const balance = getFragmentBalance(rule.FragmentTypeID)
  try {
    const tiers = JSON.parse(rule.Tiers) as { cost: number; amount: number }[]
    return tiers.some(t => balance >= t.cost)
  } catch {
    return false
  }
}

async function handleRedeem(rule: RedemptionRule) {
  if (!currentUserId.value) return
  try {
    const result = await redeem(rule.ID, currentUserId.value)
    toast.success(`已兑换 ${result.Credits.length} 张${rule.RewardName}`)
    await rewardStore.loadRewardOverview(currentUserId.value)
  } catch (e: any) {
    toast.error('兑换失败：' + (e.message || '未知错误'))
  }
}

async function handleUseCredit(c: any) {
  try {
    await useCredit(c.ID)
    toast.success('已使用，等待家长核销')
    await rewardStore.loadCredits(currentUserId.value, creditStatus.value)
    await rewardStore.loadCreditCounts(currentUserId.value)
  } catch (e: any) {
    toast.error('操作失败：' + (e.message || '未知错误'))
  }
}

async function switchCreditStatus(status: any) {
  creditStatus.value = status
  await rewardStore.loadCredits(currentUserId.value, status)
}

function formatDateTime(s: string): string {
  const d = new Date(s)
  return d.toLocaleString('zh-CN', { month: 'numeric', day: 'numeric', hour: '2-digit', minute: '2-digit' })
}

// 初始化
onMounted(async () => {
  if (currentUserId.value) {
    await rewardStore.loadRewardOverview(currentUserId.value)
    await rewardStore.loadLogs(currentUserId.value)
  }
})
</script>