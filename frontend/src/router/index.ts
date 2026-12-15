import { createRouter, createWebHistory } from 'vue-router'
import { useAuthStore } from '@/stores/auth'

const routes = [
  {
    path: '/login',
    name: 'Login',
    component: () => import('@/views/auth/Login.vue'),
    meta: { public: true },
  },
  {
    path: '/register',
    name: 'Register',
    component: () => import('@/views/auth/Register.vue'),
    meta: { public: true },
  },
  { path: '/', name: 'Home', component: () => import('@/views/home/Home.vue') },
  {
    path: '/courses',
    name: 'CourseHome',
    component: () => import('@/views/course/CourseHome.vue'),
  },
  {
    path: '/courses/add',
    name: 'CourseAdd',
    component: () => import('@/views/course/CourseAdd.vue'),
  },
  {
    path: '/courses/:id',
    name: 'CourseDetail',
    component: () => import('@/views/course/CourseDetail.vue'),
  },
  { path: '/records', name: 'Records', component: () => import('@/views/course/RecordsView.vue') },
  {
    path: '/workouts',
    name: 'WorkoutTrend',
    component: () => import('@/views/workout/WorkoutTrend.vue'),
  },
  {
    path: '/workouts/add',
    name: 'WorkoutAdd',
    component: () => import('@/views/workout/WorkoutAdd.vue'),
  },
  {
    path: '/workouts/history',
    name: 'WorkoutHistory',
    component: () => import('@/views/workout/WorkoutHistory.vue'),
  },
  {
    path: '/workouts/plans',
    name: 'WorkoutPlanList',
    component: () => import('@/views/workout/WorkoutPlanList.vue'),
  },
  {
    path: '/workouts/plans/new',
    name: 'WorkoutPlanNew',
    component: () => import('@/views/workout/WorkoutPlanEdit.vue'),
  },
  {
    path: '/workouts/plans/:id',
    name: 'WorkoutPlanEdit',
    component: () => import('@/views/workout/WorkoutPlanEdit.vue'),
  },
  {
    path: '/settings/users',
    name: 'UserManage',
    component: () => import('@/views/user/UserManage.vue'),
    meta: { permission: 'admin:users' },
  },

  // 静态路径必须放在动态 /todos/:id 之前
  { path: '/todos', name: 'TodoHome', component: () => import('@/views/todo/TodoHome.vue') },
  { path: '/todos/all', name: 'TodoList', component: () => import('@/views/todo/TodoList.vue') },
  { path: '/todos/new', name: 'TodoNew', component: () => import('@/views/todo/TodoEdit.vue') },
  {
    path: '/todos/categories',
    name: 'CategoryManage',
    component: () => import('@/views/todo/CategoryManage.vue'),
  },
  { path: '/todos/tags', name: 'TagManage', component: () => import('@/views/todo/TagManage.vue') },
  {
    path: '/todos/:id/edit',
    name: 'TodoEdit',
    component: () => import('@/views/todo/TodoEdit.vue'),
  },
  {
    path: '/todos/:id',
    name: 'TodoDetail',
    component: () => import('@/views/todo/TodoDetail.vue'),
  },

  {
    path: '/settings/rewards',
    name: 'RewardSettings',
    component: () => import('@/views/reward/RewardSettings.vue'),
    meta: { permission: 'reward:manage' },
  },
  {
    path: '/rewards',
    name: 'RewardHome',
    component: () => import('@/views/reward/RewardHome.vue'),
  },
  {
    path: '/approvals',
    name: 'ApprovalCenter',
    component: () => import('@/views/approval/ApprovalCenter.vue'),
    meta: { permission: 'course:confirm' },
  },
  { path: '/pending-consumptions', redirect: '/approvals' },
  { path: '/rewards/confirm', redirect: '/approvals' },

  {
    path: '/vocab',
    name: 'VocabDashboard',
    component: () => import('@/views/vocab/VocabDashboard.vue'),
    meta: { permission: 'vocab:read' },
  },
  {
    path: '/finance',
    name: 'FinanceDashboard',
    component: () => import('@/views/finance/FinanceDashboard.vue'),
    meta: { requiresAuth: true },
  },
  // 用户端
  {
    path: '/pet',
    component: () => import('@/features/pet/PetHome.vue'),
  },
  {
    path: '/pet/shop',
    component: () => import('@/features/pet/PetShop.vue'),
  },
  {
    path: '/pet/dress-up',
    component: () => import('@/features/pet/PetDressUp.vue'),
  },
  // 管理端
  {
    path: '/settings/pets',
    component: () => import('@/features/pet/PetSettings.vue'),
    meta: { requiresPermission: 'pet:manage' },
  },
  { path: '/:pathMatch(.*)*', redirect: '/' },
]

const router = createRouter({
  history: createWebHistory(),
  routes,
})

router.beforeEach(async (to) => {
  const auth = useAuthStore()

  if (to.meta.public) return true
  if (!auth.token) return '/login'

  if (!auth.user) {
    try {
      await auth.fetchMe()
    } catch {
      return '/login'
    }
  }

  const isChild = auth.user?.Role === 'child'

  // /rewards 只给 child
  const isRewardsRoute = to.path === '/rewards'
  if (isRewardsRoute && !isChild) {
    return '/'
  }

  // child 路由限制
  const CHILD_ALLOWED = [
    '/',
    '/vocab',
    '/todos',
    '/todos/all',
    '/todos/new',
    '/todos/categories',
    '/todos/tags',
    '/rewards',
  ]
  if (isChild) {
    const allowed = CHILD_ALLOWED.some((p) => to.path === p || to.path.startsWith(p + '/'))
    const isTodoDetail = /^\/todos\/[^/]+(\/edit)?$/.test(to.path)
    if (!allowed && !isTodoDetail) {
      return '/todos'
    }
  }

  if (to.meta.permission && !auth.hasPermission(to.meta.permission as string)) {
    alert('无权限访问该页面')
    return isChild ? '/todos' : '/'
  }

  return true
})

export default router
