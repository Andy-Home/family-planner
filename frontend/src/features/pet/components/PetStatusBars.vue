<template>
  <div class="space-y-2">
    <StatusBar label="饥饿度" :value="hunger" color="orange" icon="🍖" />
    <StatusBar label="心情" :value="mood" color="pink" icon="😊" />
    <StatusBar label="经验" :value="expPercent" color="purple" icon="⭐" :text="expText" />
  </div>
</template>

<script setup lang="ts">
import StatusBar from './StatusBar.vue'

defineProps<{
  hunger: number
  mood: number
  expPercent: number
  expText: string
}>()
</script>
