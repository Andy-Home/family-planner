import { defineStore } from 'pinia'
import { ref } from 'vue'
import { listAccounts, type Account } from '@/api/finance'

export const useFinanceStore = defineStore('finance', () => {
  const accounts = ref<Account[]>([])
  const loading = ref(false)

  // 数据版本号：任何"流水/余额"变更后自增，
  // 各视图 watch 它来自动刷新，避免父组件手动调 ref 方法的脆弱链路
  const transactionsVersion = ref(0)

  const bumpTransactions = () => {
    transactionsVersion.value++
  }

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
    transactionsVersion,
    bumpTransactions,
    loadAccounts,
  }
})
