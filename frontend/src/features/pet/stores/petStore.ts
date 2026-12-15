import { defineStore } from 'pinia'
import { ref, computed } from 'vue'
import {
  getPet,
  feedPet,
  playPet,
  adoptPet,
  equipDecoration,
  unequipDecoration,
  type Pet,
  type PetSpecies,
} from '@/api/pet'
import type { PetState, Equipment } from '../types'
import { getDecorationUrl } from '../assets/decorations'

export const usePetStore = defineStore('pet', () => {
  // 本地宠物状态（兼容原有 PetModule 的展示逻辑）
  const pet = ref<PetState>({
    name: '小管家',
    level: 1,
    exp: 0,
    maxExp: 100,
    mood: 'happy',
    lastInteractAt: new Date().toISOString(),
  })

  const isSleeping = ref(false)

  // 后端数据
  const serverPet = ref<Pet | null>(null)
  const species = ref<PetSpecies | null>(null)
  const equipment = ref<Equipment[]>([])
  const loading = ref(false)
  const hasPet = computed(() => !!serverPet.value)

  // 等级进度
  const levelProgress = computed(() => {
    if (!serverPet.value) return 0
    const { Exp, ExpToNext } = serverPet.value
    return Math.floor((Exp / ExpToNext) * 100)
  })

  // 升级回调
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

  // ⭐ 从后端加载宠物
  async function loadPet() {
    loading.value = true
    try {
      const p = await getPet()
      serverPet.value = p
      species.value = p.Species || null

      // 同步到本地 PetState（兼容 PetModule 展示）
      pet.value = {
        name: p.Name,
        level: p.Level,
        exp: p.Exp,
        maxExp: p.ExpToNext,
        mood: p.Mood >= 70 ? 'happy' : p.Mood >= 30 ? 'neutral' : 'sad',
        lastInteractAt: new Date().toISOString(),
      }

      // 装备映射
      equipment.value = (p.Equipment || []).map((eq) => ({
        slot: eq.Slot,
        imageUrl: getDecorationUrl(eq.Decoration?.ImageURL || ''),
      }))
    } catch {
      // 404 = 没宠物
      serverPet.value = null
      species.value = null
      equipment.value = []
    } finally {
      loading.value = false
    }
  }

  // ⭐ 领养
  async function adopt(speciesID: number, name: string) {
    const p = await adoptPet({ SpeciesID: speciesID, Name: name })
    serverPet.value = p
    species.value = p.Species || null
    return p
  }

  // ⭐ 喂食
  async function feed() {
    if (!serverPet.value) return
    await feedPet(serverPet.value.ID)
    await loadPet()
  }

  // ⭐ 玩耍
  async function play() {
    if (!serverPet.value) return
    const oldLevel = serverPet.value.Level
    await playPet(serverPet.value.ID)
    await loadPet()
    const newLevel = serverPet.value?.Level || oldLevel
    if (newLevel > oldLevel) {
      emitLevelUp(newLevel, oldLevel)
    }
  }

  // ⭐ 装备/卸下
  async function equip(decorationID: number) {
    if (!serverPet.value) return
    await equipDecoration(serverPet.value.ID, { DecorationID: decorationID })
    await loadPet()
  }
  async function unequip(slot: string) {
    if (!serverPet.value) return
    await unequipDecoration(serverPet.value.ID, { Slot: slot })
    await loadPet()
  }

  // 本地加经验（仅 PetModule 点击互动用——不影响后端）
  function addLocalExp(amount: number) {
    if (isSleeping.value) return
    pet.value.exp += amount
    if (pet.value.exp >= pet.value.maxExp) {
      pet.value.exp -= pet.value.maxExp
      pet.value.level++
      pet.value.maxExp = Math.floor(pet.value.maxExp * 1.5)
      pet.value.mood = 'happy'
    }
  }

  const toggleSleep = () => {
    isSleeping.value = !isSleeping.value
    pet.value.mood = isSleeping.value ? 'neutral' : 'happy'
  }

  return {
    pet,
    serverPet,
    species,
    equipment,
    loading,
    hasPet,
    isSleeping,
    levelProgress,
    onLevelUp,
    loadPet,
    adopt,
    feed,
    play,
    equip,
    unequip,
    addLocalExp,
    toggleSleep,
  }
})
