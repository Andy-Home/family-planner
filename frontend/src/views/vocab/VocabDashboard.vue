<template>
  <div class="max-w-5xl mx-auto space-y-6 pb-12">
    <!-- 面包屑 -->
    <div class="flex items-center gap-2 text-sm text-gray-500">
      <router-link to="/" class="hover:text-purple-600 transition">🏠 首页</router-link>
      <span>/</span>
      <span class="text-gray-700 font-medium">📖 英语阅读</span>
    </div>

    <!-- ============ 区域一：Token 配置 ============ -->
    <div class="bg-white rounded-2xl shadow-sm border border-gray-100 p-6 space-y-4">
      <div class="flex items-center justify-between">
        <h2 class="text-lg font-bold text-gray-800 flex items-center gap-2">🔑 墨墨背单词配置</h2>
        <span
          v-if="vocabStore.tokenStatus"
          :class="[
            'text-xs px-2.5 py-1 rounded-full font-medium',
            vocabStore.tokenStatus.configured
              ? 'bg-green-50 text-green-600'
              : 'bg-red-50 text-red-600',
          ]"
        >
          {{ vocabStore.tokenStatus.configured ? '已配置' : '未配置' }}
        </span>
      </div>

      <div
        v-if="vocabStore.tokenStatus?.configured"
        class="bg-gray-50 rounded-xl p-4 flex items-center justify-between"
      >
        <div>
          <div class="text-sm text-gray-700 font-medium font-mono">
            {{ vocabStore.tokenStatus.masked_token }}
          </div>
          <div class="text-xs text-gray-400 mt-1">
            最后更新: {{ formatDate(vocabStore.tokenStatus.updated_at) }}
          </div>
        </div>
        <button
          class="text-sm text-purple-600 hover:text-purple-700 font-medium px-3 py-1.5 rounded-lg hover:bg-purple-50 transition"
          @click="showTokenInput = !showTokenInput"
        >
          {{ showTokenInput ? '取消' : '重新配置' }}
        </button>
      </div>

      <div v-if="!vocabStore.tokenStatus?.configured || showTokenInput" class="space-y-3">
        <div class="flex gap-2">
          <input
            v-model="tokenInput"
            :type="showTokenText ? 'text' : 'password'"
            placeholder="粘贴墨墨开放 API Token"
            class="flex-1 rounded-xl border-gray-200 focus:border-purple-400 focus:ring-2 focus:ring-purple-100 p-2.5 text-sm font-mono"
          />
          <button
            class="px-3 py-2 border border-gray-200 rounded-xl text-gray-500 hover:bg-gray-50"
            @click="showTokenText = !showTokenText"
          >
            {{ showTokenText ? '🙈' : '👁️' }}
          </button>
        </div>
        <div class="flex gap-2">
          <button
            :disabled="savingToken"
            class="px-4 py-2 rounded-xl bg-purple-600 text-white text-sm font-medium hover:bg-purple-700 disabled:opacity-50 transition"
            @click="handleSaveToken"
          >
            {{ savingToken ? '验证中...' : '保存并验证' }}
          </button>
        </div>
      </div>
    </div>

    <!-- ============ 区域二：学习数据与同步 ============ -->
    <div class="bg-white rounded-2xl shadow-sm border border-gray-100 p-6 space-y-6">
      <div class="flex items-center justify-between">
        <h2 class="text-lg font-bold text-gray-800">📊 学习数据</h2>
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

      <div class="grid grid-cols-2 sm:grid-cols-4 gap-4">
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

    <!-- ============ 区域三：生成短文 ============ -->
    <div class="bg-white rounded-2xl shadow-sm border border-gray-100 p-6 space-y-6">
      <h2 class="text-lg font-bold text-gray-800">✨ 生成专属短文</h2>

      <!-- 表单区 -->
      <div class="grid grid-cols-1 sm:grid-cols-2 gap-4">
        <div>
          <label class="block text-sm font-medium text-gray-700 mb-1.5">主题</label>
          <select v-model="theme" class="w-full rounded-xl border-gray-200 p-2.5 text-sm">
            <option v-for="t in themes" :key="t" :value="t">{{ t }}</option>
          </select>
        </div>
        <div>
          <label class="block text-sm font-medium text-gray-700 mb-1.5">目标水平</label>
          <select v-model="targetLevel" class="w-full rounded-xl border-gray-200 p-2.5 text-sm">
            <option v-for="l in levels" :key="l" :value="l">{{ l }}</option>
          </select>
        </div>
      </div>

      <button
        :disabled="!canGenerate || isGenerating"
        class="w-full py-3 rounded-xl bg-gradient-to-r from-purple-600 to-indigo-600 text-white font-medium shadow-md hover:shadow-lg disabled:opacity-50 transition-all flex items-center justify-center gap-2"
        @click="handleGenerate"
      >
        <span v-if="isGenerating" class="animate-spin text-xl">⏳</span>
        <span>{{ isGenerating ? 'AI 正在奋笔疾书...' : '🚀 生成短文' }}</span>
      </button>

      <!-- 等待动画区 -->
      <div
        v-if="isGenerating"
        class="bg-purple-50 rounded-2xl p-8 flex flex-col items-center justify-center space-y-4"
      >
        <div class="text-5xl animate-bounce">🪄</div>
        <div class="text-purple-700 font-medium text-lg transition-all duration-500">
          {{ loadingText }}
        </div>
        <div class="w-full max-w-md h-2 bg-purple-100 rounded-full overflow-hidden">
          <div
            class="h-full bg-purple-500 transition-all duration-1000 ease-out"
            :style="{ width: `${progress}%` }"
          />
        </div>
        <div class="w-full max-w-md mt-4 space-y-3 opacity-30">
          <div class="h-4 bg-purple-200 rounded w-3/4 animate-pulse" />
          <div class="h-4 bg-purple-200 rounded w-full animate-pulse" />
          <div class="h-4 bg-purple-200 rounded w-5/6 animate-pulse" />
        </div>
      </div>

      <!-- 生成结果区 -->
      <Transition name="fade">
        <div v-if="generatedArticle" class="space-y-6 pt-4 border-t border-gray-100">
          <!-- 英文短文 -->
          <div>
            <div class="flex items-center justify-between mb-3">
              <h3 class="font-bold text-gray-800">📝 英文短文</h3>
              <span class="text-xs text-purple-600 bg-purple-50 px-2 py-1 rounded-md"
                >{{ generatedArticle.theme }} · {{ generatedArticle.target_level }}</span
              >
            </div>
            <!-- 用 v-html 解析 ** 加粗，并赋予漂亮的样式 -->
            <div
              class="text-gray-800 text-lg leading-relaxed font-serif"
              v-html="renderedArticle"
            />
          </div>

          <!-- 中文翻译 -->
          <div>
            <button
              class="text-sm text-purple-600 font-medium mb-2 flex items-center gap-1"
              @click="showTranslation = !showTranslation"
            >
              {{ showTranslation ? '▼ 收起翻译' : '▶ 展开中文翻译' }}
            </button>
            <div
              v-if="showTranslation"
              class="bg-gray-50 p-4 rounded-xl text-gray-600 text-sm leading-relaxed"
            >
              {{ generatedArticle.translation }}
            </div>
          </div>

          <!-- 词汇校验 -->
          <div class="bg-indigo-50/50 rounded-xl p-4 text-sm text-indigo-900 space-y-2">
            <div class="font-bold flex items-center gap-2">📊 词汇使用情况：</div>
            <div>
              今日新词（<span class="text-purple-600 font-bold">{{
                generatedArticle.used_new_words.length
              }}</span>
              / {{ generatedArticle.new_words.length }}）：
              <span
                v-for="w in generatedArticle.new_words"
                :key="w"
                :class="[
                  'inline-block mr-1',
                  generatedArticle.used_new_words.includes(w)
                    ? 'text-purple-600 font-bold'
                    : 'text-gray-400 line-through',
                ]"
                >{{ w }}</span
              >
            </div>
            <div
              v-if="generatedArticle.used_background_words.length > 0"
              class="text-gray-600 pt-1"
            >
              参考背景词：<span
                v-for="w in generatedArticle.used_background_words"
                :key="w"
                class="inline-block mr-1"
                >{{ w }}</span
              >
            </div>
          </div>
        </div>
      </Transition>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted, onUnmounted } from 'vue'
import { useVocabStore } from '@/stores/vocab'
import {
  saveMaimemoToken,
  syncFull,
  syncToday,
  generateArticle,
  getTaskStatus,
  type ArticleResp,
} from '@/api/vocab'
import { toast } from '@/composables/useToast'

const vocabStore = useVocabStore()

// ============ Token 状态 ============
const tokenInput = ref('')
const showTokenText = ref(false)
const showTokenInput = ref(false)
const savingToken = ref(false)

// ============ 同步状态 ============
const syncingFull = ref(false)
const syncingToday = ref(false)

// ============ 生成状态 ============
const theme = ref('校园')
const targetLevel = ref('CET-4')
const themes = ['校园', '旅行', '科技', '环保', '职场', '日常生活']
const levels = ['CET-4', 'CET-6', '考研', '雅思', '托福']

const isGenerating = ref(false)
const generatedArticle = ref<ArticleResp | null>(null)
const showTranslation = ref(false)

// 进度动画相关
const progress = ref(0)
const loadingText = ref('')
const generateSteps = [
  { text: '🧠 正在从你的词库中提取灵感...', progress: 15 },
  { text: '📝 AI 正在构思故事情节...', progress: 45 },
  { text: '✨ 正在将新词融入短文中...', progress: 75 },
  { text: '🎉 马上就好，正在润色排版...', progress: 95 },
]
let progressTimer: any = null
let pollTimer: any = null

// ============ 计算属性 ============
const canSync = computed(() => vocabStore.tokenStatus?.configured && !vocabStore.loading)
const canGenerate = computed(
  () => vocabStore.tokenStatus?.configured && (vocabStore.stats?.today_new_count || 0) > 0,
)

// 渲染加粗
const renderedArticle = computed(() => {
  if (!generatedArticle.value) return ''
  return generatedArticle.value.article.replace(
    /\*\*(.*?)\*\*/g,
    '<strong class="text-purple-600 font-bold bg-purple-50 px-1 rounded">$1</strong>',
  )
})

// ============ 工具函数 ============
const formatDate = (iso?: string) => {
  if (!iso) return ''
  return new Date(iso).toLocaleString('zh-CN')
}
const formatDateShort = (iso?: string) => {
  if (!iso) return ''
  const d = new Date(iso)
  return `${d.getMonth() + 1}月${d.getDate()}日 ${String(d.getHours()).padStart(2, '0')}:${String(d.getMinutes()).padStart(2, '0')}`
}

// ============ 业务操作 ============
async function handleSaveToken() {
  if (!tokenInput.value.trim()) return toast.warning('请输入 Token')
  savingToken.value = true
  try {
    await saveMaimemoToken(tokenInput.value.trim())
    toast.success('Token 保存成功')
    tokenInput.value = ''
    showTokenInput.value = false
    await vocabStore.loadTokenStatus()
  } catch (e: any) {
    toast.error(e.message || '保存失败')
  } finally {
    savingToken.value = false
  }
}

async function handleSyncFull() {
  syncingFull.value = true
  try {
    const res = await syncFull()
    if (res.added > 0) {
      toast.success(`同步完成！新增 ${res.added} 个词汇，总计 ${res.total} 个`)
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

// ============ 核心：生成短文轮询 ============
async function handleGenerate() {
  if (isGenerating.value) return
  isGenerating.value = true
  generatedArticle.value = null
  showTranslation.value = false
  progress.value = 0
  loadingText.value = generateSteps[0].text

  // 启动假进度条
  let stepIdx = 0
  progressTimer = setInterval(() => {
    stepIdx++
    if (stepIdx < generateSteps.length) {
      progress.value = generateSteps[stepIdx].progress
      loadingText.value = generateSteps[stepIdx].text
    }
  }, 2500)

  try {
    // 1. 发起异步任务
    const { task_id } = await generateArticle({
      theme: theme.value,
      target_level: targetLevel.value,
    })

    // 2. 每 2 秒轮询一次
    pollTimer = setInterval(async () => {
      try {
        const res = await getTaskStatus(task_id)

        if (res.status === 'success') {
          clearInterval(pollTimer)
          clearInterval(progressTimer)
          progress.value = 100
          loadingText.value = '✅ 生成完成！'

          await new Promise((r) => setTimeout(r, 400))
          isGenerating.value = false
          generatedArticle.value = res.data!
          toast.success('短文生成成功！')
        } else if (res.status === 'failed') {
          clearInterval(pollTimer)
          clearInterval(progressTimer)
          isGenerating.value = false
          toast.error(res.error || '生成失败，请重试')
        }
        // 如果是 pending / processing，继续静默等待
      } catch (e) {
        // 网络波动，继续等，不中断轮询
        console.warn('轮询失败，等待重试', e)
      }
    }, 2000)
  } catch (e: any) {
    // 发起本身失败（比如触发了 429 重复请求）
    clearInterval(progressTimer)
    isGenerating.value = false
    toast.error(e.message || '无法发起生成')
  }
}

// ============ 生命周期 ============
onMounted(() => {
  vocabStore.init()
})

onUnmounted(() => {
  if (progressTimer) clearInterval(progressTimer)
  if (pollTimer) clearInterval(pollTimer)
})
</script>

<style scoped>
/* 淡入淡出动画 */
.fade-enter-active,
.fade-leave-active {
  transition: opacity 0.3s ease;
}
.fade-enter-from,
.fade-leave-to {
  opacity: 0;
}
</style>
