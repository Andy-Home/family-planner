<template>
  <div class="max-w-lg mx-auto bg-white rounded-2xl shadow-lg border border-gray-100 p-6">
    <h1 class="text-2xl font-bold mb-6 flex items-center gap-2">
      <span>➕</span> 添加课程 <span class="text-sm font-normal text-gray-400">— {{ appStore.currentChild }}</span>
    </h1>
    <form @submit.prevent="handleSubmit" class="space-y-4">
      <div>
        <label class="block text-sm font-medium text-gray-700">课程名称</label>
        <input v-model="form.CourseName" type="text" class="w-full rounded-xl border-gray-200 focus:border-purple-400 focus:ring-2 focus:ring-purple-200 transition p-2.5 text-sm" required />
      </div>
      <div class="grid grid-cols-2 gap-4">
        <div>
          <label class="block text-sm font-medium text-gray-700">总课时</label>
          <input v-model.number="form.TotalHours" type="number" step="0.5" min="0.5" class="w-full rounded-xl border-gray-200 focus:border-purple-400 focus:ring-2 focus:ring-purple-200 transition p-2.5 text-sm" required />
        </div>
        <div>
          <label class="block text-sm font-medium text-gray-700">总价 (¥)</label>
          <input v-model.number="totalPrice" type="number" step="0.01" min="0" class="w-full rounded-xl border-gray-200 focus:border-purple-400 focus:ring-2 focus:ring-purple-200 transition p-2.5 text-sm" required />
        </div>
      </div>
      <div v-if="form.TotalHours && totalPrice" class="text-sm text-gray-500">
        单价：¥{{ (totalPrice / form.TotalHours).toFixed(2) }}
      </div>
      <div>
        <label class="block text-sm font-medium text-gray-700">老师（可选）</label>
        <input v-model="form.Teacher" type="text" class="w-full rounded-xl border-gray-200 focus:border-purple-400 focus:ring-2 focus:ring-purple-200 transition p-2.5 text-sm" />
      </div>
      <div>
        <label class="block text-sm font-medium text-gray-700">上课地点（可选）</label>
        <input v-model="form.Location" type="text" class="w-full rounded-xl border-gray-200 focus:border-purple-400 focus:ring-2 focus:ring-purple-200 transition p-2.5 text-sm" />
      </div>
      <button type="submit" class="w-full py-2.5 px-4 rounded-xl font-medium transition flex items-center justify-center gap-2 bg-purple-600 text-white hover:bg-purple-700 shadow-md">创建课程</button>
    </form>
  </div>
</template>

<script setup lang="ts">
import { reactive, ref } from 'vue'
import { useRouter } from 'vue-router'
import { useAppStore } from '@/stores/app'
import { createCourse } from '@/api/course'
import type { Course } from '@/types/course'

const router = useRouter()
const appStore = useAppStore()
const totalPrice = ref(0)

const form = reactive<Partial<Course>>({
  ChildName: appStore.currentChild,
  CourseName: '',
  TotalHours: 0,
  PricePerHour: 0,
  Teacher: '',
  Location: '',
})

const handleSubmit = async () => {
  if (!form.CourseName || !form.TotalHours || totalPrice.value <= 0) {
    alert('请完整填写信息')
    return
  }
  form.PricePerHour = totalPrice.value / form.TotalHours
  form.TotalPrice = totalPrice.value
  await createCourse(form)
  router.push('/courses')
}
</script>