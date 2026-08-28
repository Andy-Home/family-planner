<template>
  <div class="max-w-2xl mx-auto bg-white rounded-2xl shadow-lg border border-gray-100 p-6">
    <h1 class="text-xl font-bold mb-6 flex items-center gap-2">
      <span class="text-2xl">➕ 添加课程</span> 
    </h1>

    <form @submit.prevent="handleSubmit" class="space-y-4">
      <!-- 课程名称 -->
      <div class="flex items-center gap-4">
        <label class="w-24 sm:w-28 text-right text-sm font-medium text-gray-700 flex-shrink-0">
          课程名称 <span class="text-red-500">*</span>
        </label>
        <input
          v-model="form.CourseName"
          type="text"
          class="flex-1 rounded-xl border-gray-200 focus:border-purple-400 focus:ring-2 focus:ring-purple-200 transition p-2.5 text-sm"
          placeholder="例如：数学思维、钢琴"
          required
        />
      </div>

      <!-- 总课时 -->
      <div class="flex items-center gap-4">
        <label class="w-24 sm:w-28 text-right text-sm font-medium text-gray-700 flex-shrink-0">
          总课时 <span class="text-red-500">*</span>
        </label>
        <input
          v-model.number="form.TotalHours"
          type="number"
          step="0.5"
          min="0.5"
          class="flex-1 rounded-xl border-gray-200 focus:border-purple-400 focus:ring-2 focus:ring-purple-200 transition p-2.5 text-sm"
          placeholder="请输入总课时"
          required
        />
      </div>

      <!-- 总价 -->
      <div class="flex items-center gap-4">
        <label class="w-24 sm:w-28 text-right text-sm font-medium text-gray-700 flex-shrink-0">
          总价 (¥) <span class="text-red-500">*</span>
        </label>
        <input
          v-model.number="totalPrice"
          type="number"
          step="0.01"
          min="0.01"
          class="flex-1 rounded-xl border-gray-200 focus:border-purple-400 focus:ring-2 focus:ring-purple-200 transition p-2.5 text-sm"
          placeholder="请输入总价"
          required
        />
      </div>

      <!-- 自动计算单价（独立行，左对齐） -->
      <div v-if="form.TotalHours && totalPrice" class="flex items-center gap-4">
        <div class="w-24 sm:w-28 flex-shrink-0"></div> <!-- 占位对齐 -->
        <div class="flex-1 text-sm text-gray-500 bg-gray-50 p-2.5 rounded-xl">
          单价：<span class="font-semibold text-purple-600">¥{{ (totalPrice / form.TotalHours).toFixed(2) }}</span> / 节
        </div>
      </div>

      <!-- 老师 / 机构 -->
      <div class="flex items-center gap-4">
        <label class="w-24 sm:w-28 text-right text-sm font-medium text-gray-700 flex-shrink-0">
          老师 / 机构
        </label>
        <input
          v-model="form.Teacher"
          type="text"
          class="flex-1 rounded-xl border-gray-200 focus:border-purple-400 focus:ring-2 focus:ring-purple-200 transition p-2.5 text-sm"
          placeholder="例如：王老师、新东方"
        />
      </div>

      <!-- 上课地点 -->
      <div class="flex items-center gap-4">
        <label class="w-24 sm:w-28 text-right text-sm font-medium text-gray-700 flex-shrink-0">
          上课地点
        </label>
        <input
          v-model="form.Location"
          type="text"
          class="flex-1 rounded-xl border-gray-200 focus:border-purple-400 focus:ring-2 focus:ring-purple-200 transition p-2.5 text-sm"
          placeholder="例如：向光跑、线上"
        />
      </div>

      <!-- 提交按钮 -->
      <div class="flex items-center gap-4 pt-2">
        <div class="w-24 sm:w-28 flex-shrink-0"></div>
        <button
          type="submit"
          class="flex-1 py-2.5 px-4 rounded-xl font-medium transition flex items-center justify-center gap-2 bg-purple-600 text-white hover:bg-purple-700 shadow-md disabled:opacity-50 disabled:cursor-not-allowed"
          :disabled="isSubmitting"
        >
          <span v-if="isSubmitting">提交中...</span>
          <span v-else>创建课程</span>
        </button>
      </div>
    </form>
  </div>
</template>

<script setup lang="ts">
import { reactive, ref, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import { useAppStore } from '@/stores/app'
import { createCourse } from '@/api/course'
import type { Course } from '@/types/course'

const router = useRouter()
const appStore = useAppStore()
const totalPrice = ref(0)
const isSubmitting = ref(false)

const form = reactive<Partial<Course>>({
  ChildName: appStore.currentChild?.Name || '',
  CourseName: '',
  TotalHours: 0,
  PricePerHour: 0,
  TotalPrice: 0,
  Teacher: '',
  Location: '',
})

const handleSubmit = async () => {
  if (!form.CourseName?.trim()) {
    alert('请输入课程名称')
    return
  }
  if (!form.TotalHours || form.TotalHours <= 0) {
    alert('请输入有效的总课时')
    return
  }
  if (!totalPrice.value || totalPrice.value <= 0) {
    alert('请输入有效的总价')
    return
  }

  form.PricePerHour = totalPrice.value / form.TotalHours
  form.TotalPrice = totalPrice.value

  isSubmitting.value = true
  try {
    await createCourse(form)
    router.push('/courses')
  } catch (error: any) {
    alert('创建失败：' + (error.message || '未知错误'))
  } finally {
    isSubmitting.value = false
  }
}

onMounted(() => {
  if (appStore.children.length === 0) {
      alert('请先添加孩子')
      router.push('/courses')
  }
})
</script>