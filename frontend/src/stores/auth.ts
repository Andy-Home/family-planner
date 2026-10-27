import { defineStore } from 'pinia'
import { ref, computed } from 'vue'
import { login as apiLogin, register as apiRegister, getMe, type User } from '@/api/auth'
import { getStoredToken, setStoredToken, clearStoredToken } from '@/api/client'

export const useAuthStore = defineStore('auth', () => {
  const token = ref<string>(getStoredToken() ?? '')
  const user = ref<User | null>(null)
  const permissions = ref<string[]>([])

  const isLoggedIn = computed(() => !!token.value)

  const setToken = (t: string) => {
    token.value = t
    if (t) setStoredToken(t)
    else clearStoredToken()
  }

  const login = async (username: string, password: string) => {
    const res = await apiLogin(username, password)
    setToken(res.Token)
    user.value = res.User
    await fetchMe()
  }

  const register = async (data: {
    FamilyName: string
    Username: string
    Password: string
    DisplayName: string
  }) => {
    const res = await apiRegister(data)
    setToken(res.Token)
    user.value = res.User
    await fetchMe()
  }

  const fetchMe = async () => {
    if (!token.value) return
    const res = await getMe()
    user.value = res.User
    permissions.value = res.Permissions || []
  }

  const logout = () => {
    setToken('')
    user.value = null
    permissions.value = []
  }

  const hasPermission = (perm: string) => permissions.value.includes(perm)

  return {
    token,
    user,
    permissions,
    isLoggedIn,
    login,
    register,
    fetchMe,
    logout,
    hasPermission,
    setToken,
  }
})
