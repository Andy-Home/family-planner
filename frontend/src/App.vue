<template>
  <div class="min-h-screen flex flex-col bg-gray-50 font-sans antialiased">
    <nav
      v-if="!isAuthPage"
      class="shrink-0 sticky top-0 z-50 bg-gradient-to-r from-purple-600 to-indigo-700 text-white shadow-lg"
    >
      <div class="w-full px-4 sm:px-6 lg:px-8 py-3 flex items-center justify-between">
        <router-link
          to="/"
          class="flex items-center gap-2 text-xl font-bold hover:opacity-90 transition"
        >
          <span class="text-2xl">🎒</span>
          <span>家庭小管家</span>
        </router-link>

        <div class="flex items-center gap-3">
          <!-- 用户菜单 -->
          <div ref="menuWrapperRef" class="relative">
            <button
              class="flex items-center gap-2 px-3 py-1.5 rounded-full bg-white/20 hover:bg-white/30 transition text-sm"
              @click="showMenu = !showMenu"
            >
              <span>👤</span>
              <span>{{ auth.user?.DisplayName || auth.user?.Username || '未登录' }}</span>
              <span class="text-xs">▼</span>
            </button>

            <Transition
              enter-active-class="transition duration-150 ease-out"
              enter-from-class="opacity-0 -translate-y-1"
              enter-to-class="opacity-100 translate-y-0"
              leave-active-class="transition duration-100 ease-in"
              leave-from-class="opacity-100"
              leave-to-class="opacity-0"
            >
              <div
                v-if="showMenu"
                class="absolute right-0 mt-2 w-48 bg-white rounded-xl shadow-xl border border-gray-100 py-1 text-gray-700 text-sm"
              >
                <div class="px-3 py-2 border-b border-gray-100 text-xs text-gray-400">
                  {{ auth.user?.Username }} · {{ roleLabel }}
                </div>
                <router-link
                  v-if="auth.hasPermission('admin:users')"
                  to="/settings/users"
                  class="block px-3 py-2 hover:bg-purple-50 transition"
                  @click="showMenu = false"
                >
                  👥 用户管理
                </router-link>
                <router-link
                  v-if="auth.hasPermission('course:confirm')"
                  to="/approvals"
                  class="flex items-center justify-between px-3 py-2 hover:bg-purple-50 transition"
                  @click="showMenu = false"
                >
                  <span>📋 审批中心</span>
                  <span
                    v-if="approvalCount > 0"
                    class="ml-2 text-xs px-1.5 py-0.5 rounded-full bg-red-500 text-white font-semibold min-w-[20px] text-center"
                  >
                    {{ approvalCount > 99 ? '99+' : approvalCount }}
                  </span>
                </router-link>
                <router-link
                  v-if="auth.hasPermission('pet:manage')"
                  to="/settings/pets"
                  class="flex items-center justify-between px-3 py-2 hover:bg-purple-50 transition"
                  @click="showMenu = false"
                >
                  <span>🐱 宠物设置</span>
                </router-link>
                <button
                  class="w-full text-left px-3 py-2 hover:bg-red-50 text-red-600 transition"
                  @click="handleLogout"
                >
                  🚪 退出登录
                </button>
              </div>
            </Transition>
          </div>
        </div>
      </div>
    </nav>

    <div :class="['flex-1 min-h-0', isAuthPage ? '' : 'w-full px-4 sm:px-6 lg:px-8 py-6']">
      <router-view v-slot="{ Component }">
        <!-- 缓存特定的页面，例如 TodoHome 和 WorkoutTrend -->
        <keep-alive :include="['TodoHome', 'WorkoutTrend']">
          <component :is="Component" :key="route.path" />
        </keep-alive>
        <Transition
          mode="out-in"
          enter-active-class="transition duration-200 ease-out"
          enter-from-class="opacity-0 translate-y-2"
          enter-to-class="opacity-100 translate-y-0"
          leave-active-class="transition duration-100 ease-in"
          leave-from-class="opacity-100"
          leave-to-class="opacity-0"
        >
        </Transition>
      </router-view>
    </div>

    <!-- Toast 挂载点 -->
    <ToastContainer />

    <!-- 挂载宠物模块 -->
    <PetModule />
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted, onUnmounted } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useAuthStore } from '@/stores/auth'
import ToastContainer from '@/components/ui/ToastContainer.vue'
import PetModule from '@/features/pet/PetModule.vue'
import { getCreditStatusCount } from '@/api/credit'
import { getApprovalCount } from '@/api/approval'

const auth = useAuthStore()
const route = useRoute()
const router = useRouter()
const showMenu = ref(false)
const approvalCount = ref(0)
const menuWrapperRef = ref<HTMLElement>()

const isAuthPage = computed(() => ['/login', '/register'].includes(route.path))
const roleLabel = computed(() => {
  const map: Record<string, string> = {
    admin: '管理员',
    member: '成员',
    viewer: '访客',
    child: '孩子',
  }
  return map[auth.user?.Role || ''] || auth.user?.Role || ''
})

async function loadApprovalCount() {
  if (!auth.hasPermission('course:confirm')) return
  try {
    const res = await getApprovalCount()
    approvalCount.value = res.PendingConsumptions + res.PendingCredits
  } catch {
    // ignore
  }
}

function handleLogout() {
  auth.logout()
  showMenu.value = false
  router.push('/login')
}

function handleClickOutside(e: MouseEvent) {
  if (menuWrapperRef.value && !menuWrapperRef.value.contains(e.target as Node)) {
    showMenu.value = false
  }
}

const pendingCreditCount = ref(0)

// 加载待核销券数量
async function loadPendingCredits() {
  if (!auth.hasPermission('reward:confirm')) return
  try {
    const counts = await getCreditStatusCount(0)
    pendingCreditCount.value = counts.used
  } catch {
    // 忽略错误
  }
}

let creditTimer: number | null = null
let approvalTimer: number | null = null

onMounted(async () => {
  document.addEventListener('mousedown', handleClickOutside)
  if (auth.token) {
    if (!auth.user) await auth.fetchMe().catch(() => {})
  }

  await loadPendingCredits()
  // 定时刷新（每 60 秒）
  creditTimer = window.setInterval(loadPendingCredits, 60000)
  await loadApprovalCount()
  approvalTimer = window.setInterval(loadApprovalCount, 60000)
})

onUnmounted(() => {
  if (creditTimer) clearInterval(creditTimer)
  if (approvalTimer) clearInterval(approvalTimer)
  document.removeEventListener('mousedown', handleClickOutside)
})
</script>
