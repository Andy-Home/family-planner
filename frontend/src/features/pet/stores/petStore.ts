// frontend/src/features/pet/stores/petStore.ts
import { defineStore } from 'pinia'
import { ref, computed } from 'vue'
import type { PetState, PetMood } from '../types'

export const usePetStore = defineStore('pet', () => {
  // 基础状态
  const pet = ref<PetState>({
    name: '小管家',
    level: 1,
    exp: 0,
    maxExp: 100,
    mood: 'happy',
    lastInteractAt: new Date().toISOString(),
  })

  // 当前是否在睡觉
  const isSleeping = ref(false)

  // 计算属性：升级进度百分比
  const levelProgress = computed(() => Math.floor((pet.value.exp / pet.value.maxExp) * 100))

  // 互动：增加经验
  const addExp = (amount: number) => {
    if (isSleeping.value) return
    pet.value.exp += amount

    // 检查升级
    if (pet.value.exp >= pet.value.maxExp) {
      pet.value.level++
      pet.value.exp -= pet.value.maxExp
      pet.value.maxExp = Math.floor(pet.value.maxExp * 1.5) // 下一级所需经验变多
      pet.value.mood = 'happy'
    }
  }

  // 互动：改变心情
  const setMood = (newMood: PetMood) => {
    pet.value.mood = newMood
  }

  // 睡眠/唤醒
  const toggleSleep = () => {
    isSleeping.value = !isSleeping.value
    pet.value.mood = isSleeping.value ? 'neutral' : 'happy'
  }

  return {
    pet,
    isSleeping,
    levelProgress,
    addExp,
    setMood,
    toggleSleep,
  }
})
