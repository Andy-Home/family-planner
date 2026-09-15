import { createRouter, createWebHistory } from 'vue-router'
import Home from '@/views/Home.vue'
import CourseHome from '@/views/CourseHome.vue'
import CourseDetail from '@/views/CourseDetail.vue'
import CourseAdd from '@/views/CourseAdd.vue'
import WorkoutHome from '@/views/WorkoutHome.vue'
import RecordsView from '@/views/RecordsView.vue'


const routes = [
  // 首页
  { path: '/', name: 'Home', component: Home },

  // 课时管理模块
  { path: '/courses', name: 'CourseHome', component: CourseHome },
  { path: '/courses/add', name: 'CourseAdd', component: CourseAdd },
  { path: '/courses/:id', name: 'CourseDetail', component: CourseDetail },
  { path: '/records', name: 'Records', component: RecordsView },

  // 运动管理模块
  { path: '/workouts', name: 'WorkoutHome', component: WorkoutHome },

  // 兜底
  { path: '/:pathMatch(.*)*', redirect: '/' },
]

const router = createRouter({
  history: createWebHistory(),
  routes,
})

export default router