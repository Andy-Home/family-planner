<template>
  <div class="flex flex-col h-full">
    <div
      class="p-4 lg:p-6 border-b border-gray-100 flex justify-between items-center shrink-0 bg-white"
    >
      <h2 class="text-lg lg:text-xl font-bold text-gray-800">📊 家庭全部流水</h2>
    </div>
    <div class="flex-1 overflow-y-auto p-4 lg:p-6 bg-gray-50/50">
      <div v-if="loading" class="text-center py-12 text-gray-400">加载中...</div>
      <TransactionList v-else :transactions="transactions" @click="emit('view-detail', $event)" />
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted, watch } from 'vue'
import { useFinanceStore } from '@/stores/finance'
import { listTransactions } from '@/api/finance'
import TransactionList from './TransactionList.vue'

const emit = defineEmits<{ (e: 'view-detail', tx: any): void }>()

const transactions = ref<any[]>([])
const loading = ref(false)
const financeStore = useFinanceStore()

const loadTransactions = async () => {
  loading.value = true
  try {
    transactions.value = await listTransactions()
  } finally {
    loading.value = false
  }
}

onMounted(loadTransactions)

defineExpose({ loadTransactions })

watch(
  () => financeStore.transactionsVersion,
  () => {
    loadTransactions()
  },
)
</script>
