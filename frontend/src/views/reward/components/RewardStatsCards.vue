<template>
  <div class="grid grid-cols-3 gap-3">
    <div class="bg-white rounded-2xl shadow-sm border border-gray-100 p-4 text-center">
      <div class="text-2xl font-bold text-purple-600">{{ stats.fragmentTypes }}</div>
      <div class="text-xs text-gray-500 mt-1">碎片类型</div>
    </div>
    <div class="bg-white rounded-2xl shadow-sm border border-gray-100 p-4 text-center">
      <div class="text-2xl font-bold text-blue-600">{{ stats.fragmentRules }}</div>
      <div class="text-xs text-gray-500 mt-1">碎片规则</div>
    </div>
    <div class="bg-white rounded-2xl shadow-sm border border-gray-100 p-4 text-center">
      <div class="text-2xl font-bold text-pink-600">{{ stats.redemptionRules }}</div>
      <div class="text-xs text-gray-500 mt-1">兑换规则</div>
    </div>
  </div>
</template>

<script setup lang="ts">
defineProps<{
  stats: { fragmentTypes: number; fragmentRules: number; redemptionRules: number }
}>()
</script>
