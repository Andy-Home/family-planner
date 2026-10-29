<template>
  <div class="w-full max-w-4xl mx-auto space-y-4">
    <!-- 面包屑 -->
    <div class="flex items-center gap-2 text-sm text-gray-500">
      <router-link
        to="/"
        class="hover:text-purple-600"
      >
        🏠 首页
      </router-link>
      <span>/</span>
      <span class="text-gray-700 font-medium">📋 审批中心</span>
    </div>

    <!-- Tab -->
    <div class="bg-white rounded-2xl shadow-md border border-gray-100 p-2 flex items-center gap-2">
      <button
        :class="[
          'flex-1 py-2.5 rounded-xl font-medium text-sm transition flex items-center justify-center gap-2',
          tab === 'consumptions'
            ? 'bg-purple-600 text-white shadow'
            : 'text-gray-600 hover:bg-gray-100',
        ]"
        @click="tab = 'consumptions'"
      >
        📌 课时确认
        <span
          v-if="counts.PendingConsumptions > 0"
          :class="[
            'text-xs px-1.5 py-0.5 rounded-full min-w-[18px] text-center',
            tab === 'consumptions' ? 'bg-white text-purple-600' : 'bg-orange-500 text-white',
          ]"
        >
          {{ counts.PendingConsumptions }}
        </span>
      </button>
      <button
        :class="[
          'flex-1 py-2.5 rounded-xl font-medium text-sm transition flex items-center justify-center gap-2',
          tab === 'credits' ? 'bg-purple-600 text-white shadow' : 'text-gray-600 hover:bg-gray-100',
        ]"
        @click="tab = 'credits'"
      >
        🎫 券核销
        <span
          v-if="counts.PendingCredits > 0"
          :class="[
            'text-xs px-1.5 py-0.5 rounded-full min-w-[18px] text-center',
            tab === 'credits' ? 'bg-white text-purple-600' : 'bg-orange-500 text-white',
          ]"
        >
          {{ counts.PendingCredits }}
        </span>
      </button>
    </div>

    <!-- 课时确认 -->
    <PendingConsumptionsPanel
      v-if="tab === 'consumptions'"
      @updated="loadCounts"
    />

    <!-- 券核销 -->
    <CreditConfirmPanel
      v-if="tab === 'credits'"
      @updated="loadCounts"
    />
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue'
import PendingConsumptionsPanel from '@/views/approval/components/PendingConsumptionsPanel.vue'
import CreditConfirmPanel from '@/views/approval/components/CreditConfirmPanel.vue'
import { getApprovalCount } from '@/api/approval'

const tab = ref<'consumptions' | 'credits'>('consumptions')
const counts = ref({ PendingConsumptions: 0, PendingCredits: 0 })

async function loadCounts() {
  try {
    counts.value = await getApprovalCount()
  } catch {
    // ignore
  }
}

onMounted(loadCounts)
</script>
