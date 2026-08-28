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

          <!-- 孩子选择器 -->
          <select
            :value="selectedChildId"
            @change="onChildChange"
            class="bg-white/30 border border-white/30 rounded-full px-3 py-1.5 text-sm text-white focus:outline-none focus:ring-2 focus:ring-white/50"
            style="min-width: 100px;"
          >
            <!-- 占位选项：当没有孩子时显示 -->
            <option value="" class="text-gray-800 bg-white" v-if="appStore.children.length === 0">
              暂无孩子，点击添加
            </option>
            <!-- 孩子列表 -->
            <option
              v-for="child in appStore.children"
              :key="child.ID"
              :value="child.ID"
              class="text-gray-800 bg-white"
            >
              {{ child.Name }}
            </option>
            <!-- 添加孩子选项（始终显示） -->
            <option value="__add__" class="text-gray-800 bg-white">➕ 添加孩子</option>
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
import { computed, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import { useAppStore } from '@/stores/app'

const appStore = useAppStore()
const router = useRouter()

const openAddCourse = () => {
  router.push('/courses/add')
}

const selectedChildId = computed(() => appStore.currentChild?.ID || '')

const onChildChange = async (event: Event) => {
  const target = event.target as HTMLSelectElement
  const value = target.value

  if (value === '__add__' || (value === '' && appStore.children.length === 0)) {
    // 无孩子时选择占位选项，实际是触发添加
    const name = prompt('请输入孩子姓名：')
    if (name && name.trim()) {
      try {
        await appStore.addChild(name.trim())
        const current = appStore.currentChild
        if (current) {
          target.value = String(current.ID)
        }
      } catch (error: any) {
        alert(error.message || '添加孩子失败，请重试')
        const current = appStore.currentChild
        target.value = current ? String(current.ID) : ''
      }
    } else {
      const current = appStore.currentChild
      target.value = current ? String(current.ID) : ''
    }
  } else if (value === '__add__') {
    // 正常添加孩子（已有孩子列表时）
    const name = prompt('请输入孩子姓名：')
    if (name && name.trim()) {
      try {
        await appStore.addChild(name.trim())
        const current = appStore.currentChild
        if (current) {
          target.value = String(current.ID)
        }
      } catch (error: any) {
        alert(error.message || '添加孩子失败，请重试')
        const current = appStore.currentChild
        target.value = current ? String(current.ID) : ''
      }
    } else {
      const current = appStore.currentChild
      target.value = current ? String(current.ID) : ''
    }
  } else {
    // 选择已有孩子
    const child = appStore.children.find(c => c.ID === Number(value))
    if (child) {
      appStore.setCurrentChild(child)
    }
  }
}

onMounted(() => {
  appStore.loadChildren()
})
</script>