<template>
  <div id="app" class="min-h-screen bg-gray-50 font-sans antialiased">
    <!-- 导航栏：只保留 Logo，点击返回首页 -->
    <nav class="sticky top-0 z-50 bg-gradient-to-r from-purple-600 to-indigo-700 text-white shadow-lg">
      <div class="container mx-auto px-4 sm:px-6 py-3">
        <router-link to="/" class="flex items-center gap-2 text-xl font-bold hover:opacity-90 transition w-fit">
          <span class="text-2xl">🎒</span>
          <span>家庭小管家</span>
        </router-link>
      </div>
    </nav>

    <!-- 路由内容 -->
    <div class="container mx-auto px-4 sm:px-6 py-6">
      <router-view />
    </div>
  </div>
</template>

<script setup lang="ts">
// 无需任何逻辑
</script>