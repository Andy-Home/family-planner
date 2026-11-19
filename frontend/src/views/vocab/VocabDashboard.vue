<template>
  <div class="max-w-4xl mx-auto space-y-6 pb-12">
    <!-- 面包屑 -->
    <div class="flex items-center gap-2 text-sm text-gray-500">
      <router-link to="/" class="hover:text-purple-600">🏠 首页</router-link>
      <span>/</span>
      <span class="text-gray-700 font-medium">✨ AI 悦读</span>
    </div>

    <!-- 顶部：Token 配置卡片 -->
    <div class="bg-white rounded-2xl shadow-sm border border-gray-100 p-6 space-y-4">
      <div class="flex items-center justify-between">
        <h2 class="text-lg font-bold text-gray-800 flex items-center gap-2">🔑 墨墨背单词配置</h2>
        <span
          v-if="vocabStore.tokenStatus"
          :class="[
            'text-xs px-2 py-1 rounded-full font-medium',
            vocabStore.tokenStatus.configured
              ? 'bg-green-50 text-green-600'
              : 'bg-red-50 text-red-600',
          ]"
        >
          {{ vocabStore.tokenStatus.configured ? '已配置' : '未配置' }}
        </span>
      </div>

      <!-- 已配置状态 -->
      <div
        v-if="vocabStore.tokenStatus?.configured"
        class="bg-gray-50 rounded-xl p-4 flex items-center justify-between"
      >
        <div>
          <div class="text-sm text-gray-700 font-medium font-mono">
            {{ vocabStore.tokenStatus.masked_token }}
          </div>
          <div class="text-xs text-gray-400 mt-1">
            最后更新于: {{ formatDate(vocabStore.tokenStatus.updated_at) }}
          </div>
        </div>
        <button
          class="text-sm text-purple-600 hover:text-purple-700 font-medium px-3 py-1.5 rounded-lg hover:bg-purple-50 transition"
          @click="showTokenInput = !showTokenInput"
        >
          {{ showTokenInput ? '取消' : '重新配置' }}
        </button>
      </div>

      <!-- 未配置 / 重新配置输入框 -->
      <div v-if="!vocabStore.tokenStatus?.configured || showTokenInput" class="space-y-3">
        <div>
          <label class="block text-sm font-medium text-gray-700 mb-1">墨墨 Token</label>
          <div class="flex gap-2">
            <input
              v-model="tokenInput"
              :type="showTokenText ? 'text' : 'password'"
              placeholder="粘贴墨墨开放 API Token"
              class="flex-1 rounded-xl border-gray-200 focus:border-purple-400 focus:ring-2 focus:ring-purple-100 p-2.5 text-sm font-mono"
            />
            <button
              class="px-3 py-2 border border-gray-200 rounded-xl text-gray-500 hover:bg-gray-50"
              :title="showTokenText ? '隐藏' : '显示'"
              @click="showTokenText = !showTokenText"
            >
              {{ showTokenText ? '🙈' : '👁️' }}
            </button>
          </div>
          <p class="text-xs text-gray-400 mt-1">
            请在墨墨开放 API 平台获取 Token，配置后我们才能同步您的学习记录。
          </p>
        </div>
        <div class="flex gap-2">
          <button
            :disabled="saving"
            class="px-4 py-2 rounded-xl bg-purple-600 text-white text-sm font-medium hover:bg-purple-700 disabled:opacity-50 transition"
            @click="handleSaveToken"
          >
            {{ saving ? '保存并验证中...' : '保存并验证' }}
          </button>
          <button
            v-if="vocabStore.tokenStatus?.configured"
            :disabled="verifying"
            class="px-4 py-2 rounded-xl bg-white border border-gray-200 text-gray-700 text-sm font-medium hover:bg-gray-50 disabled:opacity-50 transition"
            @click="handleVerifyToken"
          >
            {{ verifying ? '测试中...' : '测试连接' }}
          </button>
        </div>
      </div>
    </div>

    <!-- 数据统计与同步 -->
    <div class="bg-white rounded-2xl shadow-sm border border-gray-100 p-6 space-y-6">
      <div class="flex items-center justify-between">
        <h2 class="text-lg font-bold text-gray-800 flex items-center gap-2">📊 学习数据</h2>
        <div class="flex gap-2">
          <button
            :disabled="!canSync || syncingToday"
            class="px-4 py-2 rounded-xl bg-gray-100 text-gray-700 text-sm font-medium hover:bg-gray-200 disabled:opacity-50 transition"
            @click="handleSyncToday"
          >
            {{ syncingToday ? '同步中...' : '同步今日' }}
          </button>
          <button
            :disabled="!canSync || syncingFull"
            class="px-4 py-2 rounded-xl bg-purple-600 text-white text-sm font-medium hover:bg-purple-700 disabled:opacity-50 transition shadow-md"
            @click="handleSyncFull"
          >
            {{ syncingFull ? '全量同步中...' : '全量同步' }}
          </button>
        </div>
      </div>

      <div v-if="vocabStore.loading" class="text-center text-gray-400 py-4">加载数据中...</div>

      <div v-else class="grid grid-cols-2 sm:grid-cols-4 gap-4">
        <div class="bg-gray-50 rounded-xl p-4 text-center">
          <div class="text-3xl font-bold text-purple-600">
            {{ vocabStore.stats?.total_learned || 0 }}
          </div>
          <div class="text-xs text-gray-500 mt-1">已学总数</div>
        </div>
        <div class="bg-gray-50 rounded-xl p-4 text-center">
          <div class="text-3xl font-bold text-blue-600">
            {{ vocabStore.stats?.recent_7d_count || 0 }}
          </div>
          <div class="text-xs text-gray-500 mt-1">最近 7 天</div>
        </div>
        <div class="bg-gray-50 rounded-xl p-4 text-center">
          <div class="text-3xl font-bold text-green-600">
            {{ vocabStore.stats?.today_new_count || 0 }}
          </div>
          <div class="text-xs text-gray-500 mt-1">今日新词</div>
        </div>
        <div
          class="bg-gray-50 rounded-xl p-4 text-center flex flex-col justify-center items-center"
        >
          <div class="text-sm font-bold text-gray-700">
            {{ formatDateShort(vocabStore.stats?.last_synced_at) || '-' }}
          </div>
          <div class="text-xs text-gray-500 mt-1">最后同步</div>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'
import { useVocabStore } from '@/stores/vocab'
import { saveMaimemoToken, verifyMaimemoToken, syncFull, syncToday } from '@/api/vocab'
import { toast } from '@/composables/useToast'

const vocabStore = useVocabStore()

const tokenInput = ref('')
const showTokenText = ref(false)
const showTokenInput = ref(false)
const saving = ref(false)
const verifying = ref(false)
const syncingFull = ref(false)
const syncingToday = ref(false)

// 只有配置了 Token 才能同步
const canSync = computed(() => vocabStore.tokenStatus?.configured && !vocabStore.loading)

// 格式化时间
const formatDate = (iso?: string) => {
  if (!iso) return ''
  return new Date(iso).toLocaleString('zh-CN')
}
const formatDateShort = (iso?: string) => {
  if (!iso) return ''
  const d = new Date(iso)
  return `${d.getMonth() + 1}月${d.getDate()}日 ${String(d.getHours()).padStart(2, '0')}:${String(d.getMinutes()).padStart(2, '0')}`
}

// 保存 Token
async function handleSaveToken() {
  if (!tokenInput.value.trim()) return toast.warning('请输入 Token')
  saving.value = true
  try {
    await saveMaimemoToken(tokenInput.value.trim())
    toast.success('Token 保存成功')
    tokenInput.value = ''
    showTokenInput.value = false
    await vocabStore.loadTokenStatus()
  } catch (e: any) {
    toast.error(e.message || '保存失败')
  } finally {
    saving.value = false
  }
}

// 验证 Token
async function handleVerifyToken() {
  verifying.value = true
  try {
    await verifyMaimemoToken()
    toast.success('连接测试成功')
    await vocabStore.loadTokenStatus()
  } catch (e: any) {
    toast.error(e.message || '连接失败')
  } finally {
    verifying.value = false
  }
}

// 全量同步
async function handleSyncFull() {
  syncingFull.value = true
  try {
    const res = await syncFull()
    // ⬇️ 根据后端返回的新结构展示
    if (res.added > 0) {
      toast.success(`同步完成！新增 ${res.added} 个词汇，当前总计 ${res.total} 个`)
    } else {
      toast.success(`同步完成！数据已是最新，总计 ${res.total} 个词汇`)
    }
    await vocabStore.loadStats()
  } catch (e: any) {
    toast.error(e.message || '同步失败')
  } finally {
    syncingFull.value = false
  }
}

// 同步今日
async function handleSyncToday() {
  syncingToday.value = true
  try {
    const res = await syncToday()
    toast.success(`今日同步完成，拉取 ${res.synced} 条记录`)
    await vocabStore.loadStats()
  } catch (e: any) {
    toast.error(e.message || '同步失败')
  } finally {
    syncingToday.value = false
  }
}

onMounted(() => {
  vocabStore.init()
})
</script>
