import { defineStore } from 'pinia'
import { ref } from 'vue'
import { listUsers, type User } from '@/api/auth'

export const useAppStore = defineStore('app', () => {
  const childUsers = ref<User[]>([])

  const loadChildUsers = async () => {
    childUsers.value = await listUsers('child')
  }

  return { childUsers, loadChildUsers }
})
