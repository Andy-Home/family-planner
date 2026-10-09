import { createRouter, createWebHistory } from 'vue-router'
import { useAuthStore } from '@/stores/auth'
import { toast } from '@/composables/useToast'

import Home from '@/views/home/Home.vue'
import Login from '@/views/auth/Login.vue'
import Register from '@/views/auth/Register.vue'
import CourseHome from '@/views/course/CourseHome.vue'
import CourseAdd from '@/views/course/CourseAdd.vue'
import CourseDetail from '@/views/course/CourseDetail.vue'
import RecordsView from '@/views/course/RecordsView.vue'
import WorkoutHome from '@/views/workout/WorkoutHome.vue'
import UserManage from '@/views/user/UserManage.vue'
import TodoHome from '@/views/todo/TodoHome.vue'
import TodoList from '@/views/todo/TodoList.vue'
import CategoryManage from '@/views/todo/CategoryManage.vue'
import TagManage from '@/views/todo/TagManage.vue'
import TemplateManage from '@/views/todo/TemplateManage.vue'
import TodoDetail from '@/views/todo/TodoDetail.vue'

const routes = [
  { path: '/login', name: 'Login', component: Login, meta: { public: true } },
  { path: '/register', name: 'Register', component: Register, meta: { public: true } },
  { path: '/', name: 'Home', component: Home },
  { path: '/courses', name: 'CourseHome', component: CourseHome },
  { path: '/courses/add', name: 'CourseAdd', component: CourseAdd },
  { path: '/courses/:id', name: 'CourseDetail', component: CourseDetail },
  { path: '/records', name: 'Records', component: RecordsView },
  { path: '/workouts', name: 'WorkoutHome', component: WorkoutHome },
  { path: '/settings/users', name: 'UserManage', component: UserManage, meta: { permission: 'admin:users' } },
  { path: '/todos', name: 'TodoHome', component: TodoHome },
  { path: '/todos/all', name: 'TodoList', component: TodoList },
  { path: '/settings/todo-categories', name: 'CategoryManage', component: CategoryManage, meta: { permission: 'todo:category' } },
  { path: '/settings/todo-tags', name: 'TagManage', component: TagManage, meta: { permission: 'todo:category' } },
  { path: '/todos/templates', name: 'TemplateManage', component: TemplateManage },
  { path: '/todos/new', name: 'TodoNew', component: TodoDetail },
  { path: '/todos/:id', name: 'TodoDetail', component: TodoDetail },
  { path: '/:pathMatch(.*)*', redirect: '/' },
]

const router = createRouter({
  history: createWebHistory(),
  routes,
})

router.beforeEach(async (to) => {
  const auth = useAuthStore()

  if (to.meta.public) {
    return true
  }

  if (!auth.token) {
    return '/login'
  }

  // 首次进入时拉取用户信息
  if (!auth.user) {
    try {
      await auth.fetchMe()
    } catch {
      return '/login'
    }
  }

  if (to.meta.permission && !auth.hasPermission(to.meta.permission as string)) {
    toast.error('无权限访问该页面')
    return '/'
  }

  return true
})

export default router