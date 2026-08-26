import { defineStore } from 'pinia'
import { ref } from 'vue'
import type { Course } from '@/types/course'
import { getCoursesByChild, getCourseDetail } from '@/api/course'

export const useCourseStore = defineStore('course', () => {
  const courses = ref<Course[]>([])          // 直接存 Course 数组
  const currentCourse = ref<Course | null>(null)

  const loadCourses = async (childName: string) => {
    courses.value = await getCoursesByChild(childName)
  }

  const loadCourseDetail = async (id: number) => {
    currentCourse.value = await getCourseDetail(id)
  }

  const clearCurrent = () => {
    currentCourse.value = null
  }

  return {
    courses,
    currentCourse,
    loadCourses,
    loadCourseDetail,
    clearCurrent,
  }
})