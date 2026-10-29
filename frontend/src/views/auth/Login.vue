<template>
  <div
    class="min-h-screen flex items-center justify-center bg-gradient-to-br from-purple-100 to-indigo-100 p-4"
  >
    <div class="w-full max-w-md bg-white rounded-2xl shadow-xl border border-gray-100 p-8">
      <div class="text-center mb-6">
        <div class="text-5xl mb-2">
          🎒
        </div>
        <h1 class="text-2xl font-bold text-gray-800">
          家庭小管家
        </h1>
        <p class="text-sm text-gray-500 mt-1">
          登录以继续
        </p>
      </div>

      <form
        class="space-y-4"
        @submit.prevent="handleLogin"
      >
        <div class="flex items-center gap-3">
          <label class="w-20 text-right text-sm font-medium text-gray-700 flex-shrink-0">用户名</label>
          <input
            v-model="username"
            type="text"
            required
            class="flex-1 rounded-xl border border-gray-200 bg-white focus:border-purple-400 focus:ring-2 focus:ring-purple-200 p-2.5 text-sm transition"
          >
        </div>
        <div class="flex items-center gap-3">
          <label class="w-20 text-right text-sm font-medium text-gray-700 flex-shrink-0">密码</label>
          <input
            v-model="password"
            type="password"
            required
            class="flex-1 rounded-xl border border-gray-200 bg-white focus:border-purple-400 focus:ring-2 focus:ring-purple-200 p-2.5 text-sm transition"
          >
        </div>

        <div
          v-if="error"
          class="text-sm text-red-500 bg-red-50 rounded-xl p-2.5"
        >
          {{ error }}
        </div>

        <button
          type="submit"
          :disabled="loading"
          class="w-full py-2.5 rounded-xl font-medium bg-purple-600 text-white hover:bg-purple-700 shadow-md disabled:opacity-50"
        >
          {{ loading ? '登录中...' : '登录' }}
        </button>
      </form>

      <div class="text-center mt-6 text-sm text-gray-500">
        还没有账号？
        <router-link
          to="/register"
          class="text-purple-600 hover:underline font-medium"
        >
          创建家庭
        </router-link>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref } from 'vue'
import { useRouter } from 'vue-router'
import { useAuthStore } from '@/stores/auth'

const router = useRouter()
const auth = useAuthStore()
const username = ref('')
const password = ref('')
const error = ref('')
const loading = ref(false)

async function handleLogin() {
  error.value = ''
  loading.value = true
  try {
    await auth.login(username.value, password.value)
    // 按角色跳转
    if (auth.user?.Role === 'child') {
      router.push('/todos')
    } else {
      router.push('/')
    }
  } catch (e: any) {
    error.value = e.message || '登录失败'
  } finally {
    loading.value = false
  }
}
</script>
