<template>
  <div class="flex flex-col h-full">
    <div
      class="p-4 lg:p-6 border-b border-gray-100 flex flex-col lg:flex-row lg:justify-between lg:items-start gap-3 shrink-0"
    >
      <div class="flex-1 min-w-0">
        <h2 class="text-xl lg:text-2xl font-bold text-gray-800 flex items-center gap-2 lg:gap-3">
          <span class="truncate">{{ account?.Name }}</span>
          <button
            class="text-gray-400 hover:text-purple-600 transition flex-shrink-0"
            @click="emit('open-account-modal', account)"
          >
            ⚙️
          </button>
        </h2>
        <div class="flex items-center gap-4 lg:gap-6 mt-3 flex-wrap">
          <div>
            <div class="text-xs text-gray-500">真实余额</div>
            <div class="text-lg lg:text-xl font-bold text-gray-900">
              ¥{{ ((account?.Balance || 0) / 100).toFixed(2) }}
            </div>
          </div>
          <div>
            <div class="text-xs text-gray-500">未分配可支配</div>
            <div class="text-lg lg:text-xl font-bold text-green-600">
              ¥{{ ((account?.UnallocatedBalance || 0) / 100).toFixed(2) }}
            </div>
          </div>
          <div
            v-if="account?.AllowOverdraft"
            class="text-xs px-2 py-1 bg-orange-50 text-orange-600 rounded"
          >
            允许透支
          </div>
        </div>
      </div>

      <div class="flex gap-2 flex-shrink-0">
        <button
          class="flex-1 lg:flex-none px-3 lg:px-4 py-2 bg-purple-50 text-purple-600 rounded-lg text-sm font-medium hover:bg-purple-100 transition"
          @click="emit('open-transaction', 'income')"
        >
          记收入
        </button>
        <button
          class="flex-1 lg:flex-none px-3 lg:px-4 py-2 bg-gray-100 text-gray-700 rounded-lg text-sm font-medium hover:bg-gray-200 transition"
          @click="emit('open-transaction', 'expense')"
        >
          记支出
        </button>
      </div>
    </div>

    <div class="flex-1 overflow-y-auto p-4 lg:p-6 bg-gray-50/50">
      <div v-if="loading" class="text-center py-12 text-gray-400">加载中...</div>
      <TransactionList v-else :transactions="transactions" @click="emit('view-detail', $event)" />
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, watch } from 'vue'
import { useFinanceStore } from '@/stores/finance'
import { listTransactions } from '@/api/finance'
import TransactionList from './TransactionList.vue'

const props = defineProps<{ accountId: number }>()
const emit = defineEmits<{
  (e: 'open-account-modal', acc?: any): void
  (e: 'open-transaction', type: 'income' | 'expense'): void
  (e: 'view-detail', tx: any): void
}>()

const financeStore = useFinanceStore()
const account = computed(() => financeStore.accounts.find((a) => a.ID === props.accountId))

const transactions = ref<any[]>([])
const loading = ref(false)

const loadData = async () => {
  if (!props.accountId) return
  loading.value = true
  try {
    transactions.value = await listTransactions(props.accountId)
  } finally {
    loading.value = false
  }
}

watch(() => props.accountId, loadData, { immediate: true })

watch(
  () => financeStore.transactionsVersion,
  () => {
    loadData()
  },
)
</script>
