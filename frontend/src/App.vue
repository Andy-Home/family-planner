<template>
  <div id="app">
    <nav class="bg-gray-800 text-white p-4">
      <div class="container mx-auto flex items-center justify-between">
        <div class="flex gap-4">
          <router-link to="/courses" class="hover:underline">课程管理</router-link>
        </div>
        <div class="flex items-center gap-2">
          <span class="text-sm">当前孩子：</span>
          <select v-model="appStore.currentChild" class="bg-gray-700 text-white rounded px-2 py-1">
            <option value="小宝">小宝</option>
            <option value="大宝">大宝</option>
            <!-- 可动态从后端获取孩子列表，也可手动维护 -->
          </select>
        </div>
      </div>
    </nav>
    <router-view />
  </div>
</template>

<script setup lang="ts">
import { useAppStore } from '@/stores/app'

const appStore = useAppStore()
</script>