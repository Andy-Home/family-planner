<template>
  <div class="bg-white rounded-2xl shadow-md border border-gray-100 p-5 text-center hover:shadow-lg transition">
    <div :class="`text-3xl font-extrabold text-${color}-600`">{{ value }}</div>
    <div class="text-sm text-gray-500">{{ label }}</div>
  </div>
</template>

<script setup lang="ts">
defineProps<{ label: string; value: string | number; color: 'purple' | 'green' | 'blue' | 'red' }>()
</script>