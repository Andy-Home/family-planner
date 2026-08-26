// frontend/src/stores/app.ts
import { defineStore } from 'pinia'
import { ref } from 'vue'

export const useAppStore = defineStore('app', () => {
  const currentChild = ref('小宝') // 默认选中

  const setCurrentChild = (name: string) => {
    currentChild.value = name
  }

  return { currentChild, setCurrentChild }
})