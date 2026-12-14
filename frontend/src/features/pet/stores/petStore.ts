import { defineStore } from 'pinia'
import { ref, computed } from 'vue'
import type { PetState, PetMood, Equipment } from '../types'

export const usePetStore = defineStore('pet', () => {
  const pet = ref<PetState>({
    name: '小管家',
    level: 1,
    exp: 0,
    maxExp: 100,
    mood: 'happy',
    lastInteractAt: new Date().toISOString(),
  })

  const isSleeping = ref(false)

  // ⭐ 装饰系统相关（占位，后端接入后填充）
  const species = ref<any>(null)
  const equipment = ref<Equipment[]>([])

  const levelProgress = computed(() => Math.floor((pet.value.exp / pet.value.maxExp) * 100))

  // ⭐ 升级事件监听（外部可注册）
  type LevelUpCallback = (newLevel: number, oldLevel: number) => void
  const levelUpCallbacks: LevelUpCallback[] = []

  function onLevelUp(cb: LevelUpCallback) {
    levelUpCallbacks.push(cb)
  }

  function emitLevelUp(newLevel: number, oldLevel: number) {
    levelUpCallbacks.forEach((cb) => {
      try {
        cb(newLevel, oldLevel)
      } catch (e) {
        console.error('levelUp callback error', e)
      }
    })
  }

  // ⭐ addExp 用 while 循环，一次加大量经验也能连续升级
  const addExp = (amount: number) => {
    if (isSleeping.value) return
    if (amount <= 0) return

    const oldLevel = pet.value.level
    pet.value.exp += amount

    while (pet.value.exp >= pet.value.maxExp) {
      pet.value.exp -= pet.value.maxExp
      pet.value.level++
      pet.value.maxExp = Math.floor(pet.value.maxExp * 1.5)
      pet.value.mood = 'happy'
    }

    if (pet.value.level > oldLevel) {
      emitLevelUp(pet.value.level, oldLevel)
    }
  }

  const setMood = (newMood: PetMood) => {
    pet.value.mood = newMood
  }

  const toggleSleep = () => {
    isSleeping.value = !isSleeping.value
    pet.value.mood = isSleeping.value ? 'neutral' : 'happy'
  }

  return {
    pet,
    isSleeping,
    species,
    equipment,
    levelProgress,
    addExp,
    setMood,
    toggleSleep,
    onLevelUp,
  }
})
