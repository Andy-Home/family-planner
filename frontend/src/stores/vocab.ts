import { defineStore } from 'pinia'
import { ref } from 'vue'
import {
  getMaimemoTokenStatus,
  getWordStats,
  type MaimemoTokenStatus,
  type WordStats,
} from '@/api/vocab'

export const useVocabStore = defineStore('vocab', () => {
  const tokenStatus = ref<MaimemoTokenStatus | null>(null)
  const stats = ref<WordStats | null>(null)
  const loading = ref(false)

  // 加载 Token 状态
  const loadTokenStatus = async () => {
    try {
      tokenStatus.value = await getMaimemoTokenStatus()
    } catch (e) {
      console.error('获取 Token 状态失败', e)
    }
  }

  // 加载词汇统计
  const loadStats = async () => {
    try {
      stats.value = await getWordStats()
    } catch (e) {
      console.error('获取词汇统计失败', e)
    }
  }

  // 初始化（并行请求）
  const init = async () => {
    loading.value = true
    await Promise.all([loadTokenStatus(), loadStats()])
    loading.value = false
  }

  return {
    tokenStatus,
    stats,
    loading,
    loadTokenStatus,
    loadStats,
    init,
  }
})
