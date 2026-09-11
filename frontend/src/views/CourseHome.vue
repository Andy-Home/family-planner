<template>
  <div class="max-w-5xl mx-auto space-y-4">
    <!-- 面包屑 -->
    <div class="flex items-center gap-2 text-sm text-gray-500">
      <router-link to="/" class="hover:text-purple-600">🏠 首页</router-link>
      <span>/</span>
      <span class="text-gray-700 font-medium">📚 课时管理</span>
    </div>

    <!-- 孩子选择器 + 添加课程按钮 -->
    <div class="bg-white rounded-2xl shadow-md border border-gray-100 p-4 flex flex-wrap items-center justify-between gap-3">
      <div class="flex items-center gap-2">
        <span class="text-sm text-gray-500">当前孩子：</span>
        <select
          :value="selectedChildId"
          @change="onChildChange"
          class="bg-gray-50 border border-gray-200 rounded-xl px-3 py-2 text-sm text-gray-700 focus:outline-none focus:ring-2 focus:ring-purple-200 focus:border-purple-400 min-w-[120px]"
        >
          <option
            v-for="child in appStore.children"
            :key="child.ID"
            :value="child.ID"
          >
            {{ child.Name }}
          </option>
          <option value="__add__">➕ 添加孩子</option>
        </select>
      </div>

      <button
        @click="router.push('/courses/add')"
        class="px-4 py-2 rounded-xl text-sm font-medium transition bg-purple-600 text-white hover:bg-purple-700 shadow-md flex items-center gap-1"
      >
        ➕ 添加课程
      </button>
    </div>

    <!-- Tab 切换 -->
    <div class="bg-white rounded-2xl shadow-md border border-gray-100 p-2 flex items-center gap-2">
      <button
        @click="tab = 'courses'"
        :class="[
          'flex-1 py-2.5 rounded-xl font-medium text-sm transition',
          tab === 'courses' ? 'bg-purple-600 text-white shadow' : 'text-gray-600 hover:bg-gray-100',
        ]"
      >
        📖 课程列表
      </button>
      <button
        @click="tab = 'records'"
        :class="[
          'flex-1 py-2.5 rounded-xl font-medium text-sm transition',
          tab === 'records' ? 'bg-purple-600 text-white shadow' : 'text-gray-600 hover:bg-gray-100',
        ]"
      >
        📋 全部记录
      </button>
    </div>

    <!-- 子页面 -->
    <CourseList v-if="tab === 'courses'" />
    <RecordsView v-else />
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import { useAppStore } from '@/stores/app'
import CourseList from './CourseList.vue'
import RecordsView from './RecordsView.vue'

const router = useRouter()
const appStore = useAppStore()
const tab = ref<'courses' | 'records'>('courses')

const selectedChildId = computed(() => {
  if (appStore.children.length === 0) return '__add__'
  return appStore.currentChild?.ID || ''
})

const onChildChange = async (event: Event) => {
  const target = event.target as HTMLSelectElement
  const value = target.value

  if (value === '__add__') {
    const name = prompt('请输入孩子姓名：')
    if (name && name.trim()) {
      try {
        await appStore.addChild(name.trim())
        const current = appStore.currentChild
        if (current) target.value = String(current.ID)
      } catch (error: any) {
        alert(error.message || '添加孩子失败，请重试')
        const current = appStore.currentChild
        target.value = current ? String(current.ID) : '__add__'
      }
    } else {
      const current = appStore.currentChild
      target.value = current ? String(current.ID) : '__add__'
    }
  } else {
    const child = appStore.children.find((c) => c.ID === Number(value))
    if (child) appStore.setCurrentChild(child)
  }
}

onMounted(() => {
  appStore.loadChildren()
})
</script>