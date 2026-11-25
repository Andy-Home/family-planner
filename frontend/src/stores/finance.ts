import { defineStore } from 'pinia'
import { ref } from 'vue'
import { listAccounts, type Account } from '@/api/finance'

export const useFinanceStore = defineStore('finance', () => {
  const accounts = ref<Account[]>([])
  const loading = ref(false)

  // 加载所有账户
  const loadAccounts = async () => {
    loading.value = true
    try {
      accounts.value = await listAccounts()
    } catch (e) {
      console.error('加载账户失败', e)
    } finally {
      loading.value = false
    }
  }

  return {
    accounts,
    loading,
    loadAccounts,
  }
})
