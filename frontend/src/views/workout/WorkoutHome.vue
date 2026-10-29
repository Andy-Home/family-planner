<template>
  <div class="max-w-5xl mx-auto space-y-4">
    <!-- 面包屑 -->
    <div class="flex items-center gap-2 text-sm text-gray-500">
      <router-link
        to="/"
        class="hover:text-purple-600"
      >
        🏠 首页
      </router-link>
      <span>/</span>
      <span class="text-gray-700 font-medium">🏋️ 运动管理</span>
    </div>

    <!-- Tab 切换 -->
    <div class="bg-white rounded-2xl shadow-md border border-gray-100 p-2 flex items-center gap-2">
      <button
        :class="[
          'flex-1 py-2.5 rounded-xl font-medium text-sm transition',
          tab === 'trend' ? 'bg-purple-600 text-white shadow' : 'text-gray-600 hover:bg-gray-100',
        ]"
        @click="tab = 'trend'"
      >
        📈 趋势分析
      </button>
      <button
        :class="[
          'flex-1 py-2.5 rounded-xl font-medium text-sm transition',
          tab === 'record' ? 'bg-purple-600 text-white shadow' : 'text-gray-600 hover:bg-gray-100',
        ]"
        @click="tab = 'record'"
      >
        ✏️ 记录锻炼
      </button>
      <button
        :class="[
          'flex-1 py-2.5 rounded-xl font-medium text-sm transition',
          tab === 'history' ? 'bg-purple-600 text-white shadow' : 'text-gray-600 hover:bg-gray-100',
        ]"
        @click="tab = 'history'"
      >
        📜 历史记录
      </button>
    </div>

    <!-- 子页面 -->
    <WorkoutTrend v-if="tab === 'trend'" />
    <WorkoutAdd v-else-if="tab === 'record'" />
    <WorkoutHistory v-else />
  </div>
</template>

<script setup lang="ts">
import { ref } from 'vue'
import WorkoutTrend from './WorkoutTrend.vue'
import WorkoutAdd from './WorkoutAdd.vue'
import WorkoutHistory from './WorkoutHistory.vue'

const tab = ref<'trend' | 'record' | 'history'>('trend')
</script>
