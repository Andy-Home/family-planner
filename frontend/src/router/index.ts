import { createRouter, createWebHistory } from 'vue-router'
import CourseList from '@/views/CourseList.vue'
import CourseDetail from '@/views/CourseDetail.vue'
import CourseAdd from '@/views/CourseAdd.vue'
import RecordsView from '@/views/RecordsView.vue'

const routes = [
  { path: '/', redirect: '/courses' },
  { path: '/courses', name: 'CourseList', component: CourseList },
  { path: '/courses/add', name: 'CourseAdd', component: CourseAdd },
  { path: '/courses/:id', name: 'CourseDetail', component: CourseDetail },
  { path: '/records', name: 'Records', component: RecordsView },
]

const router = createRouter({
  history: createWebHistory(),
  routes,
})

export default router