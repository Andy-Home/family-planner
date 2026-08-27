<template>
  <div id="app" class="min-h-screen bg-gray-50 font-sans antialiased">
    <!-- 导航栏 -->
    <nav class="sticky top-0 z-50 bg-gradient-to-r from-purple-600 to-indigo-700 text-white shadow-lg">
      <div class="container mx-auto px-4 sm:px-6 py-3 flex flex-wrap items-center justify-between gap-3">
        <div class="flex items-center gap-2 text-xl font-bold">
          <span class="text-2xl animate-bounce">🎒</span>
          <span>课时管理助手 <span class="text-sm font-normal opacity-80 hidden sm:inline">— 孩子的培训班小管家</span></span>
        </div>
        <div class="flex flex-wrap items-center gap-2 sm:gap-4">
          <router-link
            to="/courses"
            class="px-3 py-1.5 rounded-full text-sm font-medium transition hover:bg-white/20 border border-transparent"
            active-class="bg-white/30 border-white/30"
          >
            🏠 首页
          </router-link>
          <router-link
            to="/records"
            class="px-3 py-1.5 rounded-full text-sm font-medium transition hover:bg-white/20 border border-transparent"
            active-class="bg-white/30 border-white/30"
          >
            📋 记录
          </router-link>
          <button
            @click="openAddCourse"
            class="px-3 py-1.5 rounded-full text-sm font-medium transition hover:bg-white/20 bg-white/20 border border-white/30 backdrop-blur-sm"
          >
            ➕ 添加课程
          </button>
          <select
            v-model="appStore.currentChild"
            class="bg-white/20 border border-white/30 rounded-full px-3 py-1.5 text-sm text-white focus:outline-none focus:ring-2 focus:ring-white/50"
          >
            <option v-for="child in ['小宝', '大宝']" :key="child" :value="child" class="text-gray-800">{{ child }}</option>
          </select>
        </div>
      </div>
    </nav>

    <!-- 路由内容 -->
    <div class="container mx-auto px-4 sm:px-6 py-6">
      <router-view />
    </div>
  </div>
</template>

<script setup lang="ts">
import { useRouter } from 'vue-router'
import { useAppStore } from '@/stores/app'

const appStore = useAppStore()
const router = useRouter()

const openAddCourse = () => {
  router.push('/courses/add')
}
</script>