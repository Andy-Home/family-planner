<template>
  <div class="max-w-5xl mx-auto space-y-4">
    <!-- 面包屑 -->
    <div class="flex items-center gap-2 text-sm text-gray-500">
      <router-link to="/" class="hover:text-purple-600">🏠 首页</router-link>
      <span>/</span>
      <span class="text-gray-700 font-medium">📚 课时管理</span>
    </div>

    <!-- 添加课程按钮 -->
    <div
      class="bg-white rounded-2xl shadow-md border border-gray-100 p-4 flex flex-wrap items-center justify-between gap-3">
      <div class="flex items-center gap-2">
        <router-link to="/records"
          class="px-4 py-2 rounded-xl text-sm font-medium transition bg-gray-100 text-gray-700 hover:bg-gray-200 flex items-center gap-1">
          📋 查看全部记录
        </router-link>
        <router-link v-if="auth.hasPermission('course:confirm')" to="/pending-consumptions"
          class="text-xs px-3 py-1.5 rounded-lg bg-white border border-gray-200 text-gray-600 hover:border-orange-300 hover:text-orange-600 transition flex items-center gap-1 relative">
          📌 待确认
          <span v-if="pendingCount > 0"
            class="ml-1 text-xs px-1.5 py-0.5 rounded-full bg-orange-500 text-white font-semibold min-w-[18px] text-center">
            {{ pendingCount }}
          </span>
        </router-link>
        <button @click="router.push('/courses/add')"
          class="px-4 py-2 rounded-xl text-sm font-medium transition bg-purple-600 text-white hover:bg-purple-700 shadow-md flex items-center gap-1">
          ➕ 添加课程
        </button>
      </div>
    </div>

    <!-- 课程列表 -->
    <CourseList />
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import CourseList from './CourseList.vue'
import { countPending } from '@/api/pending'
import { useAuthStore } from '@/stores/auth'

const router = useRouter()

const auth = useAuthStore()
const pendingCount = ref(0)

async function loadPendingCount() {
  if (!auth.hasPermission('course:confirm')) return
  try {
    const res = await countPending()
    pendingCount.value = res.Count
  } catch (e) { }
}

onMounted(() => {
  loadPendingCount()
})
</script>