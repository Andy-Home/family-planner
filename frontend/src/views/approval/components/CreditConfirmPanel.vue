<template>
  <div class="bg-white rounded-2xl shadow-sm border border-gray-100 p-4">
    <div class="flex items-center justify-between mb-3">
      <h3 class="font-bold text-gray-800">待核销的券</h3>
      <div class="flex items-center gap-2">
        <span class="text-sm text-gray-500">{{ pendingCredits.length }} 张</span>
        <button
          v-if="pendingCredits.length > 1"
          :disabled="batchProcessing"
          class="... disabled:opacity-50 disabled:cursor-not-allowed"
          @click="handleConfirmAll"
        >
          {{ batchProcessing ? '处理中...' : '✓ 全部核销' }}
        </button>
      </div>
    </div>

    <div v-if="loading" class="text-center py-8 text-gray-400">加载中...</div>
    <div v-else-if="pendingCredits.length === 0" class="text-center py-12 text-gray-400">
      <div class="text-4xl mb-2">🎉</div>
      <div class="text-sm">没有待核销的券</div>
    </div>
    <div v-else class="space-y-3">
      <div
        v-for="c in pendingCredits"
        :key="c.ID"
        class="border border-orange-100 bg-orange-50/30 rounded-xl p-4"
      >
        <div class="flex items-center gap-3 mb-3">
          <!-- 券图片 -->
          <div
            class="w-16 h-16 rounded-xl flex items-center justify-center overflow-hidden flex-shrink-0 bg-white"
          >
            <RewardIcon :image-url="c.RewardImage" emoji="🎫" size="xl" />
          </div>

          <div class="flex-1 min-w-0">
            <div class="font-bold text-gray-800">
              {{ c.RewardName }}
            </div>
            <div class="text-xs text-gray-500 mt-0.5">
              {{ getUserName(c.ChildUserID) }} ·
              {{ c.UsedAt ? formatDateTime(c.UsedAt) : '已使用' }}
            </div>
          </div>
        </div>

        <div class="flex gap-2">
          <button
            class="flex-1 py-2 rounded-lg text-sm font-medium bg-green-500 text-white hover:bg-green-600 transition"
            @click="handleConfirm(c)"
          >
            ✓ 确认核销
          </button>
          <button
            class="flex-1 py-2 rounded-lg text-sm font-medium bg-red-50 text-red-600 hover:bg-red-100 transition"
            @click="handleReject(c)"
          >
            ✗ 拒绝
          </button>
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
import RewardIcon from '@/components/business/RewardIcon.vue'

const emit = defineEmits<{ (e: 'updated'): void }>()

const credits = ref<RewardCredit[]>([])
const familyUsers = ref<User[]>([])
const loading = ref(false)

const pendingCredits = computed(() => credits.value.filter((c) => c.Status === 'used'))

const batchProcessing = ref(false)

function getUserName(id: number): string {
  const u = familyUsers.value.find((u) => u.ID === id)
  return u ? u.DisplayName : '未知'
}

async function load() {
  loading.value = true
  try {
    credits.value = await listCredits(0, 'used')
  } catch (e: any) {
    toast.error('加载失败：' + (e.message || '未知错误'))
  } finally {
    loading.value = false
  }
}

async function loadFamilyUsers() {
  try {
    familyUsers.value = await listUsers()
  } catch {
    // ignore
  }
}

async function handleConfirm(c: RewardCredit) {
  if (!confirm(`确认核销「${c.RewardName}」吗？`)) return
  try {
    await confirmCredit(c.ID)
    toast.success('已核销')
    await load()
    emit('updated')
  } catch (e: any) {
    toast.error('操作失败：' + (e.message || '未知错误'))
  }
}

async function handleReject(c: RewardCredit) {
  if (!confirm('确定拒绝吗？券会退回孩子的"待使用"列表。')) return
  try {
    await rejectCredit(c.ID)
    toast.success('已拒绝')
    await load()
    emit('updated')
  } catch (e: any) {
    toast.error('操作失败：' + (e.message || '未知错误'))
  }
}

async function handleConfirmAll() {
  if (batchProcessing.value) return
  if (!confirm(`确定核销全部 ${pendingCredits.value.length} 张券吗？`)) return
  batchProcessing.value = true
  try {
    let success = 0
    let failed = 0
    for (const c of pendingCredits.value) {
      try {
        await confirmCredit(c.ID)
        success++
      } catch {
        failed++
      }
    }
    if (failed > 0) {
      toast.warning(`已核销 ${success} 张，${failed} 张失败`)
    } else {
      toast.success(`已核销 ${success} 张`)
    }
    await load()
    emit('updated')
  } finally {
    batchProcessing.value = false
  }
}

function formatDateTime(s: string): string {
  const d = new Date(s)
  return d.toLocaleString('zh-CN', {
    month: 'numeric',
    day: 'numeric',
    hour: '2-digit',
    minute: '2-digit',
  })
}

onMounted(async () => {
  await Promise.all([load(), loadFamilyUsers()])
})
</script>
