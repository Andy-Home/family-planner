<template>
  <div class="w-full max-w-3xl mx-auto space-y-4">
    <div class="flex items-center gap-2 text-sm text-gray-500">
      <router-link to="/" class="hover:text-purple-600">🏠 首页</router-link>
      <span>/</span>
      <router-link to="/todos" class="hover:text-purple-600">📝 待办事项</router-link>
      <span>/</span>
      <span class="text-gray-700 font-medium">🎫 券核销</span>
    </div>

    <div class="bg-white rounded-2xl shadow-sm border border-gray-100 p-6">
      <div class="flex items-center justify-between mb-4">
        <h2 class="text-lg font-bold">待核销的券</h2>
        <div class="flex items-center gap-2">
          <span class="text-sm text-gray-500">{{ pendingCredits.length }} 张</span>
          <button v-if="pendingCredits.length > 1" @click="handleConfirmAll"
            class="text-xs px-3 py-1.5 rounded-lg bg-green-500 text-white hover:bg-green-600 transition">
            ✓ 全部核销
          </button>
        </div>
      </div>

      <div v-if="pendingCredits.length === 0" class="text-center py-12 text-gray-400">
        <div class="text-4xl mb-2">🎉</div>
        <div>没有待核销的券</div>
      </div>
      <div v-else class="space-y-3">
        <div v-for="c in pendingCredits" :key="c.ID" class="border border-orange-100 bg-orange-50/30 rounded-xl p-4">
          <div class="flex items-center gap-3 mb-3">
            <div class="text-2xl">🎫</div>
            <div class="flex-1">
              <div class="font-bold text-gray-800">{{ c.RewardName }}</div>
              <div class="text-xs text-gray-500">
                {{ getUserName(c.ChildUserID) }} · 使用于 {{ formatDateTime(c.UsedAt!) }}
              </div>
            </div>
          </div>
          <div class="flex gap-2">
            <button @click="handleConfirm(c)"
              class="flex-1 py-2 rounded-lg text-sm font-medium bg-green-500 text-white hover:bg-green-600 transition">
              ✓ 确认核销
            </button>
            <button @click="handleReject(c)"
              class="flex-1 py-2 rounded-lg text-sm font-medium bg-red-50 text-red-600 hover:bg-red-100 transition">
              ✗ 拒绝
            </button>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'
import { listCredits, confirmCredit, rejectCredit, type RewardCredit } from '@/api/credit'
import { listUsers, type User } from '@/api/auth'
import { toast } from '@/composables/useToast'

const credits = ref<RewardCredit[]>([])
const familyUsers = ref<User[]>([])

const pendingCredits = computed(() => credits.value.filter(c => c.Status === 'used'))

function getUserName(id: number): string {
  const u = familyUsers.value.find(u => u.ID === id)
  return u ? u.DisplayName : '未知'
}

async function load() {
  credits.value = await listCredits(0, 'used')
}

async function handleConfirm(c: RewardCredit) {
  if (!confirm(`确认核销「${c.RewardName}」吗？`)) return
  try {
    await confirmCredit(c.ID)
    toast.success('已核销')
    await load()
  } catch (e: any) {
    toast.error('操作失败：' + (e.message || '未知错误'))
  }
}

async function handleReject(c: RewardCredit) {
  if (!confirm(`确定拒绝该券吗？券会退回孩子的"待使用"列表。`)) return
  try {
    await rejectCredit(c.ID)
    toast.success('已拒绝')
    await load()
  } catch (e: any) {
    toast.error('操作失败：' + (e.message || '未知错误'))
  }
}

async function handleConfirmAll() {
  if (!confirm(`确定核销全部 ${pendingCredits.value.length} 张券吗？`)) return
  let success = 0
  for (const c of pendingCredits.value) {
    try {
      await confirmCredit(c.ID)
      success++
    } catch (e) {
      // 单条失败不影响其他
    }
  }
  toast.success(`已核销 ${success} 张`)
  await load()
}

function formatDateTime(s: string): string {
  const d = new Date(s)
  return d.toLocaleString('zh-CN', { month: 'numeric', day: 'numeric', hour: '2-digit', minute: '2-digit' })
}

onMounted(async () => {
  await Promise.all([
    load(),
    listUsers().then(u => { familyUsers.value = u }).catch(() => { }),
  ])
})
</script>