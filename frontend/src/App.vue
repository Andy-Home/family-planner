<template>
  <div class="min-h-screen bg-gray-50 font-sans antialiased">
    <nav v-if="!isAuthPage" class="sticky top-0 z-50 bg-gradient-to-r from-purple-600 to-indigo-700 text-white shadow-lg">
      <div class="w-full px-4 sm:px-6 lg:px-8 py-3 flex items-center justify-between">
        <!-- 左侧 Logo -->
        <router-link to="/" class="flex items-center gap-2 text-xl font-bold hover:opacity-90 transition">
          <span class="text-2xl">🎒</span>
          <span>家庭小管家</span>
        </router-link>

        <!-- 右侧操作区 -->
        <div class="flex items-center gap-3">
          <!-- 孩子选择器：仅非 child 角色显示 -->
          <template v-if="auth.user && auth.user.Role !== 'child'">
            <select
              v-if="appStore.childUsers.length > 0"
              :value="appStore.currentChild?.ID || ''"
              @change="onChildChange"
              class="bg-white/20 border border-white/30 rounded-full px-3 py-1.5 text-sm text-white focus:outline-none focus:ring-2 focus:ring-white/50"
            >
              <option
                v-for="child in appStore.childUsers"
                :key="child.ID"
                :value="child.ID"
                class="text-gray-800 bg-white"
              >
                {{ child.DisplayName }}
              </option>
            </select>

            <span
              v-else
              class="text-xs bg-white/20 border border-white/30 rounded-full px-3 py-1.5 text-white/80"
            >
              暂无孩子
            </span>
          </template>

          <!-- 用户菜单 -->
          <div class="relative" ref="menuWrapperRef">
            <button
              @click="showMenu = !showMenu"
              class="flex items-center gap-2 px-3 py-1.5 rounded-full bg-white/20 hover:bg-white/30 transition text-sm"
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
              <div v-if="showMenu"
                class="absolute right-0 mt-2 w-44 bg-white rounded-xl shadow-xl border border-gray-100 py-1 text-gray-700 text-sm">
                <div class="px-3 py-2 border-b border-gray-100 text-xs text-gray-400">
                  {{ auth.user?.Username }} · {{ roleLabel }}
                </div>
                <router-link v-if="auth.hasPermission('admin:users')" to="/settings/users"
                  @click="showMenu = false"
                  class="block px-3 py-2 hover:bg-purple-50 transition">
                  👥 用户管理
                </router-link>
                <router-link v-if="auth.hasPermission('todo:category')" to="/settings/todo-categories"
                  @click="showMenu = false"
                  class="block px-3 py-2 hover:bg-purple-50 transition">
                  📚 分类管理
                </router-link>
                <router-link v-if="auth.hasPermission('todo:category')" to="/settings/todo-tags"
                  @click="showMenu = false"
                  class="block px-3 py-2 hover:bg-purple-50 transition">
                  🏷️ 标签管理
                </router-link>
                <button @click="handleLogout"
                  class="w-full text-left px-3 py-2 hover:bg-red-50 text-red-600 transition">
                  🚪 退出登录
                </button>
              </div>
            </Transition>
          </div>
        </div>
      </div>
    </nav>

    <div :class="isAuthPage ? '' : 'w-full px-4 sm:px-6 lg:px-8 py-6'">
      <router-view />
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted, onUnmounted } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useAuthStore } from '@/stores/auth'
import { useAppStore } from '@/stores/app'

const auth = useAuthStore()
const route = useRoute()
const router = useRouter()
const showMenu = ref(false)
const appStore = useAppStore()
const menuWrapperRef = ref<HTMLElement>()

const isAuthPage = computed(() => ['/login', '/register'].includes(route.path))
const roleLabel = computed(() => {
  const map: Record<string, string> = { admin: '管理员', member: '成员', viewer: '访客' }
  return map[auth.user?.Role || ''] || auth.user?.Role || ''
})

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

function onChildChange(e: Event) {
  const target = e.target as HTMLSelectElement
  const child = appStore.childUsers.find(u => u.ID === Number(target.value))
  if (child) appStore.setCurrentChild(child)
}

onMounted(async () => {
  document.addEventListener('mousedown', handleClickOutside)
  if (auth.token) {
    if (!auth.user) await auth.fetchMe().catch(() => {})
    if (auth.user?.Role !== 'child') {
      await appStore.loadChildUsers().catch(() => {})
    }
  }
})

onUnmounted(() => {
  document.removeEventListener('mousedown', handleClickOutside)
})
</script>