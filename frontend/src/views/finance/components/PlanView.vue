<template>
  <div class="flex flex-col h-full bg-gray-50/50">
    <div
      class="p-4 lg:p-6 border-b border-gray-100 flex justify-between items-center shrink-0 bg-white"
    >
      <h2 class="text-lg lg:text-xl font-bold text-gray-800">🎯 储蓄目标</h2>
      <button
        class="px-3 lg:px-4 py-2 rounded-xl bg-purple-600 text-white text-sm font-medium hover:bg-purple-700 transition shadow-md"
        @click="emit('open-plan-modal')"
      >
        ➕ 新建计划
      </button>
    </div>

    <div class="flex-1 overflow-y-auto p-4 lg:p-6">
      <div class="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-3 gap-4 lg:gap-6">
        <div
          v-for="plan in plans"
          :key="plan.ID"
          :data-testid="`plan-card-${plan.Name}`"
          class="bg-white rounded-2xl shadow-sm border border-gray-100 p-4 lg:p-5 flex flex-col gap-3 lg:gap-4 hover:shadow-md transition"
        >
          <div class="flex justify-between items-start">
            <div class="font-bold text-gray-800 text-base lg:text-lg truncate pr-2">
              {{ plan.Name }}
            </div>
            <button
              class="text-gray-400 hover:text-purple-600 text-sm flex-shrink-0"
              @click="emit('open-plan-modal', plan)"
            >
              ✏️
            </button>
          </div>

          <div v-if="plan.TargetAmount > 0" class="space-y-2">
            <div class="flex justify-between text-sm">
              <span class="text-purple-600 font-bold text-lg lg:text-xl">
                {{ plan.Progress?.toFixed(1) }}%
              </span>
              <span class="text-gray-400 text-xs lg:text-sm">
                目标 ¥{{ (plan.TargetAmount / 100).toFixed(2) }}
              </span>
            </div>
            <div class="w-full h-2.5 bg-gray-100 rounded-full overflow-hidden">
              <div
                class="h-full bg-gradient-to-r from-purple-400 to-purple-600 rounded-full transition-all duration-500"
                :style="{ width: `${plan.Progress}%` }"
              ></div>
            </div>
          </div>
          <div v-else class="text-sm text-gray-500">未设置目标金额</div>

          <div
            class="mt-auto pt-3 lg:pt-4 border-t border-gray-50 flex justify-between items-center flex-wrap gap-2"
          >
            <div>
              <div class="text-xs text-gray-500">当前已存</div>
              <div class="font-bold text-gray-800">
                ¥{{ (plan.CurrentBalance / 100).toFixed(2) }}
              </div>
            </div>
            <div class="flex gap-2">
              <button
                class="px-3 py-1.5 bg-green-50 text-green-600 rounded-lg text-xs font-medium hover:bg-green-100 transition"
                @click="emit('open-deposit', plan)"
              >
                存入
              </button>
              <button
                class="px-3 py-1.5 bg-red-50 text-red-600 rounded-lg text-xs font-medium hover:bg-red-100 transition"
                @click="emit('open-withdraw', plan)"
              >
                取出
              </button>
            </div>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted, watch } from 'vue'
import { listPlans } from '@/api/finance'
import { useFinanceStore } from '@/stores/finance'
const financeStore = useFinanceStore()

const emit = defineEmits<{
  (e: 'open-plan-modal', plan?: any): void
  (e: 'open-deposit', plan: any): void
  (e: 'open-withdraw', plan: any): void
}>()

const plans = ref<any[]>([])

const loadPlans = async () => {
  plans.value = await listPlans()
}

onMounted(loadPlans)

defineExpose({ loadPlans })

watch(
  () => financeStore.transactionsVersion,
  () => {
    loadPlans()
  },
)
</script>
