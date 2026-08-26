<template>
  <div class="container mx-auto p-4">
    <h1 class="text-2xl font-bold mb-4">{{ appStore.currentChild }} 的课程</h1>
    <router-link to="/courses/add" class="bg-blue-500 text-white px-4 py-2 rounded hover:bg-blue-600">
      + 添加课程
    </router-link>
    <div class="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-4 mt-4">
      <CourseCard
        v-for="course in courseStore.courses"
        :key="course.ID"
        :course="course"
        @click="goToDetail(course.ID)"
      />
    </div>
  </div>
</template>

<script setup lang="ts">
import { onMounted } from 'vue'
import { watch } from 'vue'
import { useRouter } from 'vue-router'
import { useCourseStore } from '@/stores/course'
import { useAppStore } from '@/stores/app'
import CourseCard from '@/components/CourseCard.vue'

const router = useRouter()
const courseStore = useCourseStore()
const appStore = useAppStore()

const goToDetail = (id: number) => {
  router.push(`/courses/${id}`)
}

onMounted(() => {
  // 加载当前孩子的课程
  courseStore.loadCourses(appStore.currentChild)
})

watch(() => appStore.currentChild, (newChild) => {
  courseStore.loadCourses(newChild)
})
</script>