import { createRouter, createWebHistory } from 'vue-router'
import { useAuthStore } from '@/stores/auth'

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
import TodoDetail from '@/views/todo/TodoDetail.vue'
import TodoEdit from '@/views/todo/TodoEdit.vue'
import RewardSettings from '@/views/reward/RewardSettings.vue'
import RewardHome from '@/views/reward/RewardHome.vue'
import ApprovalCenter from '@/views/approval/ApprovalCenter.vue'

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
  { path: '/todos', name: 'TodoHome', component: TodoHome },
  { path: '/todos/all', name: 'TodoList', component: TodoList },
  { path: '/todos/new', name: 'TodoNew', component: TodoEdit },
  { path: '/todos/:id/edit', name: 'TodoEdit', component: TodoEdit },  // 放在 :id 之前
  { path: '/todos/:id', name: 'TodoDetail', component: TodoDetail },
  { path: '/todos/categories', name: 'CategoryManage', component: CategoryManage },
  { path: '/todos/tags', name: 'TagManage', component: TagManage },
  { path: '/settings/rewards', name: 'RewardSettings', component: RewardSettings, meta: { permission: 'reward:manage' } },
  { path: '/rewards', name: 'RewardHome', component: RewardHome },
  { path: '/approvals', name: 'ApprovalCenter', component: ApprovalCenter, meta: { permission: 'course:confirm' } },
  { path: '/pending-consumptions', redirect: '/approvals' },
  { path: '/rewards/confirm', redirect: '/approvals' },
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

  // ===== 新增：child 角色限制 =====
  const CHILD_ALLOWED = [
    '/todos',           // 待办首页
    '/todos/all',       // 全部待办
    '/todos/new',       // 新建
    '/todos/categories',
    '/todos/tags',
    '/rewards',         // 奖励池
  ]
  const isChild = auth.user?.Role === 'child'
  if (isChild) {
    const allowed = CHILD_ALLOWED.some(p => 
      to.path === p || to.path.startsWith(p + '/')
    )
    // 特例：/todos/:id 和 /todos/:id/edit
    const isTodoDetail = /^\/todos\/[^/]+(\/edit)?$/.test(to.path)
    if (!allowed && !isTodoDetail) {
      return '/todos'
    }
  }
  // ===== 结束新增 =====

  if (to.meta.permission && !auth.hasPermission(to.meta.permission as string)) {
    alert('无权限访问该页面')
    return isChild ? '/todos' : '/'
  }

  return true
})

export default router