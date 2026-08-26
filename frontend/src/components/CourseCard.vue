<template>
  <div class="border rounded-lg p-4 shadow hover:shadow-lg cursor-pointer transition" @click="$emit('click')">
    <h3 class="text-lg font-semibold">{{ course.CourseName }}</h3>
    <p class="text-gray-600">孩子：{{ course.ChildName }}</p>
    <p class="text-gray-600">剩余课时：{{ course.RemainingHours }} / {{ course.TotalHours }}</p>
    <p class="text-gray-600">单价：¥{{ course.PricePerHour }}</p>
    <p v-if="course.Teacher" class="text-gray-600">老师：{{ course.Teacher }}</p>
  </div>
</template>

<script setup lang="ts">
import type { Course } from '@/types/course'

defineProps<{ course: Course }>()
defineEmits<{ (e: 'click'): void }>()
</script>