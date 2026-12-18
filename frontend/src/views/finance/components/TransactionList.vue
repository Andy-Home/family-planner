<template>
  <div class="space-y-4 lg:space-y-6">
    <div
      v-if="!groupedTransactions || Object.keys(groupedTransactions).length === 0"
      class="text-center py-12 text-gray-400"
    >
      暂无流水记录
    </div>

    <div v-for="(txs, date) in groupedTransactions" :key="date">
      <div
        class="flex items-center justify-between mb-2 px-1 lg:px-2 text-xs font-medium text-gray-500 flex-wrap gap-1"
      >
        <span>{{ formatDateHeader(date) }}</span>
        <span class="whitespace-nowrap">
          收入: <span class="text-green-600">¥{{ getDayTotal(txs, 'income') }}</span> 支出:
          <span class="text-gray-800">¥{{ getDayTotal(txs, 'expense') }}</span>
        </span>
      </div>

      <div class="bg-white rounded-xl shadow-sm border border-gray-100 overflow-hidden">
        <div
          v-for="(tx, idx) in txs"
          :key="tx.ID"
          :class="[
            'flex items-center gap-2 lg:gap-4 p-3 lg:p-4 hover:bg-gray-50 transition cursor-pointer',
            idx !== txs.length - 1 ? 'border-b border-gray-100' : '',
          ]"
          @click="$emit('click', tx)"
        >
          <div
            :class="[
              'w-9 h-9 lg:w-10 lg:h-10 rounded-full flex items-center justify-center text-base lg:text-lg flex-shrink-0',
              tx.Type === 'income' ? 'bg-green-50 text-green-600' : 'bg-red-50 text-red-600',
            ]"
          >
            {{ tx.Type === 'income' ? '📥' : '📤' }}
          </div>

          <div class="flex-1 min-w-0">
            <div class="flex items-center gap-1.5 lg:gap-2 flex-wrap">
              <span class="text-sm font-medium text-gray-800 truncate">
                {{ tx.Category?.Icon || '📁' }} {{ tx.Category?.Name || '未分类' }}
              </span>
              <span class="text-[10px] lg:text-xs text-gray-400 bg-gray-100 px-1.5 py-0.5 rounded">
                {{ tx.Account?.Name || '未知账户' }}
              </span>
            </div>
            <div class="text-xs text-gray-400 mt-1 truncate">
              {{ tx.Note || '无备注' }}
            </div>
          </div>

          <div
            :class="[
              'text-sm lg:text-base font-bold whitespace-nowrap flex-shrink-0',
              tx.Type === 'income' ? 'text-green-600' : 'text-gray-900',
            ]"
          >
            {{ tx.Type === 'income' ? '+' : '-' }} ¥{{ (tx.Amount / 100).toFixed(2) }}
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'

const props = defineProps<{ transactions: any[] }>()
defineEmits<{ (e: 'click', tx: any): void }>()

const groupedTransactions = computed(() => {
  const groups: Record<string, any[]> = {}
  if (!props.transactions) return groups
  props.transactions.forEach((tx) => {
    const dateStr = tx.Date.split('T')[0]
    if (!groups[dateStr]) groups[dateStr] = []
    groups[dateStr].push(tx)
  })
  return groups
})

const getDayTotal = (txs: any[], type: string) => {
  const sum = txs.filter((t) => t.Type === type).reduce((acc, t) => acc + t.Amount, 0)
  return (sum / 100).toFixed(2)
}

const formatDateHeader = (dateStr: string) => {
  const today = new Date().toISOString().split('T')[0]
  if (dateStr === today) return '今天'
  const d = new Date(dateStr)
  return `${d.getMonth() + 1}月${d.getDate()}日`
}
</script>
