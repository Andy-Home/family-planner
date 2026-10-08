import { defineStore } from 'pinia'
import { ref } from 'vue'
import { listUsers, type User } from '@/api/auth'

export const useAppStore = defineStore('app', () => {
  const childUsers = ref<User[]>([])
  const currentChild = ref<User | null>(null)

  const loadChildUsers = async () => {
    const users = await listUsers('child')
    childUsers.value = users
    if (users.length > 0 && !currentChild.value) {
      currentChild.value = users[0]
    }
    // 当前孩子在列表中不存在时，重置
    if (currentChild.value && !users.some(u => u.ID === currentChild.value!.ID)) {
      currentChild.value = users.length > 0 ? users[0] : null
    }
  }

  const setCurrentChild = (child: User) => {
    currentChild.value = child
  }

  return { childUsers, currentChild, loadChildUsers, setCurrentChild }
})