<template>
  <div class="bg-white rounded-2xl shadow-sm border border-gray-100 overflow-hidden">
    <button
      class="w-full flex items-center justify-between px-4 py-3 hover:bg-gray-50/50 transition"
      @click="open = !open"
    >
      <div class="flex items-center gap-2">
        <h2 class="text-base font-bold text-gray-800">
          {{ title }}
        </h2>
        <span
          v-if="showCount"
          :class="['text-xs font-medium px-2 py-0.5 rounded-full', badgeClass]"
        >
          {{ count }}
        </span>
      </div>
      <span
        class="text-gray-400 text-sm transition-transform"
        :class="{ 'rotate-180': open }"
      >
        ▼
      </span>
    </button>

    <Transition
      enter-active-class="transition duration-200 ease-out"
      enter-from-class="opacity-0 -translate-y-2"
      enter-to-class="opacity-100 translate-y-0"
      leave-active-class="transition duration-150 ease-in"
      leave-from="opacity-100"
      leave-to="opacity-0 -translate-y-2"
    >
      <div
        v-if="open"
        class="px-4 pb-4"
      >
        <div
          v-if="subtitle"
          class="text-xs text-gray-400 mb-3"
        >
          {{ subtitle }}
        </div>
        <slot />
      </div>
    </Transition>
  </div>
</template>

<script setup lang="ts">
import { ref, computed } from 'vue'

const props = withDefaults(
  defineProps<{
    title: string
    count?: number
    showCount?: boolean
    defaultOpen?: boolean
    accent?: 'orange' | 'purple' | 'blue' | 'gray' | 'pink'
    subtitle?: string
  }>(),
  {
    count: 0,
    showCount: true,
    defaultOpen: true,
    accent: 'gray',
  },
)

const open = ref(props.defaultOpen)

const badgeClass = computed(() => {
  switch (props.accent) {
    case 'orange':
      return 'bg-orange-100 text-orange-600'
    case 'purple':
      return 'bg-purple-100 text-purple-600'
    case 'blue':
      return 'bg-blue-100 text-blue-600'
    case 'pink':
      return 'bg-pink-100 text-pink-600'
    default:
      return 'bg-gray-100 text-gray-600'
  }
})
</script>
