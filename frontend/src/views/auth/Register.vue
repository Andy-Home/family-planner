<template>
  <div
    class="min-h-screen flex items-center justify-center bg-gradient-to-br from-purple-100 to-indigo-100 p-4"
  >
    <div class="w-full max-w-md bg-white rounded-2xl shadow-xl border border-gray-100 p-8">
      <div class="text-center mb-6">
        <div class="text-5xl mb-2">
          🏡
        </div>
        <h1 class="text-2xl font-bold text-gray-800">
          创建你的家庭
        </h1>
        <p class="text-sm text-gray-500 mt-1">
          注册后你将自动成为家庭管理员
        </p>
      </div>

      <form
        class="space-y-4"
        @submit.prevent="handleRegister"
      >
        <div class="flex items-center gap-3">
          <label class="w-20 text-right text-sm font-medium text-gray-700 flex-shrink-0">家庭名</label>
          <input
            v-model="form.FamilyName"
            type="text"
            required
            placeholder="如：安迪家"
            class="flex-1 rounded-xl border border-gray-200 bg-white focus:border-purple-400 focus:ring-2 focus:ring-purple-200 p-2.5 text-sm transition"
          >
        </div>
        <div class="flex items-center gap-3">
          <label class="w-20 text-right text-sm font-medium text-gray-700 flex-shrink-0">显示名</label>
          <input
            v-model="form.DisplayName"
            type="text"
            required
            placeholder="如：爸爸"
            class="flex-1 rounded-xl border border-gray-200 bg-white focus:border-purple-400 focus:ring-2 focus:ring-purple-200 p-2.5 text-sm transition"
          >
        </div>
        <div class="flex items-center gap-3">
          <label class="w-20 text-right text-sm font-medium text-gray-700 flex-shrink-0">用户名</label>
          <input
            v-model="form.Username"
            type="text"
            required
            placeholder="字母、数字、下划线"
            class="flex-1 rounded-xl border border-gray-200 bg-white focus:border-purple-400 focus:ring-2 focus:ring-purple-200 p-2.5 text-sm transition"
          >
        </div>
        <div class="flex items-center gap-3">
          <label class="w-20 text-right text-sm font-medium text-gray-700 flex-shrink-0">密码</label>
          <input
            v-model="form.Password"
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
          {{ loading ? '创建中...' : '创建家庭' }}
        </button>
      </form>

      <div class="text-center mt-6 text-sm text-gray-500">
        已有账号？
        <router-link
          to="/login"
          class="text-purple-600 hover:underline font-medium"
        >
          登录
        </router-link>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { reactive, ref } from 'vue'
import { useRouter } from 'vue-router'
import { useAuthStore } from '@/stores/auth'

const router = useRouter()
const auth = useAuthStore()
const error = ref('')
const loading = ref(false)

const form = reactive({
  FamilyName: '',
  Username: '',
  Password: '',
  DisplayName: '',
})

async function handleRegister() {
  error.value = ''
  loading.value = true
  try {
    await auth.register({ ...form })
    router.push('/')
  } catch (e: any) {
    error.value = e.message || '注册失败'
  } finally {
    loading.value = false
  }
}
</script>
