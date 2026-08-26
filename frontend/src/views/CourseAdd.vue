<template>
  <div class="container mx-auto p-4 max-w-md">
    <h1 class="text-2xl font-bold mb-4">为 {{ appStore.currentChild }} 添加课程</h1>
    <form @submit.prevent="handleSubmit" class="space-y-3">
      <div>
        <label>课程名称</label>
        <input v-model="form.CourseName" type="text" class="border p-2 w-full" required />
      </div>
      <div>
        <label>总课时</label>
        <input v-model.number="form.TotalHours" type="number" step="0.5" min="0.5" class="border p-2 w-full" required />
      </div>
      <div>
        <label>总价 (¥)</label>
        <input v-model.number="form.TotalPrice" type="number" step="1" min="0" class="border p-2 w-full" required />
        <!-- 单价自动计算并显示 -->
        <p v-if="form.TotalHours && form.TotalPrice" class="text-sm text-gray-500">
          单价：¥{{ (form.TotalPrice / form.TotalHours).toFixed(2) }}
        </p>
      </div>
      <div>
        <label>老师（可选）</label>
        <input v-model="form.Teacher" type="text" class="border p-2 w-full" />
      </div>
      <div>
        <label>上课地点（可选）</label>
        <input v-model="form.Location" type="text" class="border p-2 w-full" />
      </div>
      <button type="submit" class="bg-blue-500 text-white px-4 py-2 rounded hover:bg-blue-600 w-full">创建课程</button>
    </form>
  </div>
</template>

<script setup lang="ts">
import { reactive } from 'vue'
import { useRouter } from 'vue-router'
import { useAppStore } from '@/stores/app'
import { createCourse } from '@/api/course'
import type { Course } from '@/types/course'

const router = useRouter()
const appStore = useAppStore()

const form = reactive<Partial<Course>>({
  ChildName: appStore.currentChild, // 自动填入全局孩子
  CourseName: '',
  TotalHours: 0,
  PricePerHour: 0,
  TotalPrice: 0,
  Teacher: '',
  Location: '',
})

const handleSubmit = async () => {
  if (!form.CourseName || !form.TotalHours || !form.TotalPrice) {
    alert('请完整填写信息')
    return
  }

  // 计算单价
  form.PricePerHour = form.TotalPrice / form.TotalHours

  try {
    await createCourse(form)
    router.push('/courses')
  } catch (e) {
    alert('创建失败：' + (e as Error).message)
  }
}
</script>