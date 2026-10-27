<template>
  <component
    :is="disabled ? 'div' : 'router-link'"
    :to="disabled ? undefined : to"
    :class="[
      'block rounded-2xl p-6 border transition',
      disabled
        ? 'bg-gray-50 border-gray-200 opacity-60 cursor-not-allowed'
        : 'bg-white border-gray-100 shadow-md hover:shadow-xl hover:-translate-y-1 cursor-pointer',
    ]"
  >
    <div class="flex items-start justify-between">
      <div
        :class="[
          'w-14 h-14 rounded-2xl flex items-center justify-center text-2xl',
          colorClasses[color].bg,
        ]"
      >
        {{ emoji }}
      </div>
      <span
        v-if="disabled"
        class="text-xs bg-gray-200 text-gray-500 px-2 py-1 rounded-full font-medium"
      >
        即将上线
      </span>
    </div>
    <h3 class="text-lg font-bold mt-4 text-gray-800">
      {{ title }}
    </h3>
    <p class="text-sm text-gray-500 mt-1 leading-relaxed">
      {{ description }}
    </p>
    <div
      v-if="!disabled"
      :class="['mt-4 text-sm font-medium flex items-center gap-1', colorClasses[color].text]"
    >
      进入 <span>→</span>
    </div>
  </component>
</template>

<script setup lang="ts">
interface Props {
  to: string
  emoji: string
  title: string
  description: string
  color: 'purple' | 'green' | 'orange' | 'blue' | 'pink'
  disabled?: boolean
}

defineProps<Props>()

const colorClasses = {
  purple: { bg: 'bg-purple-100', text: 'text-purple-600' },
  green: { bg: 'bg-green-100', text: 'text-green-600' },
  orange: { bg: 'bg-orange-100', text: 'text-orange-600' },
  blue: { bg: 'bg-blue-100', text: 'text-blue-600' },
  pink: { bg: 'bg-pink-100', text: 'text-pink-600' },
}
</script>
