<template>
  <div class="max-w-4xl mx-auto p-4 space-y-4">
    <div class="flex items-center justify-between">
      <div class="flex items-center gap-2 text-sm text-gray-500">
        <router-link to="/pet" class="hover:text-purple-600">🐱 我的宠物</router-link>
        <span>/</span>
        <span class="text-gray-700 font-medium">👗 装扮</span>
      </div>
      <PetPointsBadge />
      <div class="flex items-center gap-2 text-sm text-gray-500">
        <!-- 原有：router-link 等 -->
        <button
          :class="[
            'px-2 py-1 rounded-lg text-xs transition',
            debugGrid ? 'bg-purple-600 text-white' : 'bg-gray-100 text-gray-600',
          ]"
          @click="debugGrid = !debugGrid"
        >
          {{ debugGrid ? '关闭网格' : '📐 调位置' }}
        </button>
      </div>
    </div>

    <div class="grid grid-cols-1 md:grid-cols-2 gap-4">
      <!-- 左侧：宠物预览 -->
      <div class="bg-gradient-to-b from-purple-50 to-white rounded-2xl p-6">
        <PetAnimationView
          :current-image="currentImage"
          :equipment="store.equipment"
          :slot-positions="slotPositions"
          :fallback-emoji="store.species?.FallbackEmoji || '🐱'"
          :size="280"
          :debug="debugGrid"
        />

        <!-- 当前装备 -->
        <div class="mt-4 space-y-2">
          <div
            v-for="slot in allSlots"
            :key="slot"
            class="flex items-center justify-between p-2 bg-white rounded-lg text-sm"
          >
            <span class="text-gray-600">{{ slotLabel(slot) }}</span>
            <div v-if="equippedBySlot(slot)" class="flex items-center gap-2">
              <img
                v-if="getDecorationUrl(equippedBySlot(slot)!.Decoration?.ImageURL)"
                :src="getDecorationUrl(equippedBySlot(slot)!.Decoration?.ImageURL)"
                class="w-8 h-8 object-contain"
              />
              <span class="text-xs">{{ equippedBySlot(slot)!.Decoration?.Name }}</span>
              <button class="text-xs text-red-500 hover:text-red-700" @click="handleUnequip(slot)">
                卸下
              </button>
            </div>
            <span v-else class="text-xs text-gray-400">未装备</span>
          </div>
        </div>
      </div>

      <!-- 右侧：我的装饰 -->
      <div class="bg-white rounded-2xl p-4">
        <div class="flex items-center justify-between mb-3">
          <h3 class="font-bold">我的装饰</h3>
          <router-link to="/pet/shop" class="text-xs text-purple-600 hover:underline">
            🛒 去商店
          </router-link>
        </div>

        <div v-if="inventory.length === 0" class="text-center py-12 text-gray-400 text-sm">
          <div class="text-4xl mb-2">🎁</div>
          <div>还没有装饰</div>
          <router-link to="/pet/shop" class="inline-block mt-3 text-purple-600 text-xs">
            去商店看看 →
          </router-link>
        </div>

        <div v-else class="grid grid-cols-3 gap-3">
          <div
            v-for="inv in inventory"
            :key="inv.ID"
            class="relative bg-gray-50 rounded-lg p-2 cursor-pointer hover:bg-purple-50 transition"
            :class="{ 'ring-2 ring-purple-400': isEquipped(inv.DecorationID) }"
            @click="handleToggleEquip(inv)"
          >
            <img
              v-if="getDecorationUrl(inv.Decoration.ImageURL)"
              :src="getDecorationUrl(inv.Decoration.ImageURL)"
              class="w-full aspect-square object-contain"
            />
            <div
              v-else
              class="w-full aspect-square flex items-center justify-center bg-gray-50 text-3xl"
            >
              🎨
            </div>
            <div class="text-xs text-center mt-1 truncate">{{ inv.Decoration.Name }}</div>
            <span v-if="isEquipped(inv.DecorationID)" class="absolute top-1 right-1 text-xs"
              >✅</span
            >
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'
import { usePetStore } from './stores/petStore'
import { getInventory, type PetInventory } from '@/api/pet'
import { usePetAnimation } from './composables/usePetAnimation'
import PetAnimationView from './components/PetAnimationView.vue'
import { toast } from '@/composables/useToast'
import { getDecorationUrl } from './assets/decorations'

const store = usePetStore()
const inventory = ref<PetInventory[]>([])
const { currentImage } = usePetAnimation()
const debugGrid = ref(false)

const allSlots = ['hat', 'glasses', 'scarf', 'handheld', 'background']

const SLOT_LABELS: Record<string, string> = {
  hat: '🎩 帽子',
  glasses: '👓 眼镜',
  scarf: '🧣 围巾',
  handheld: '🎁 手持',
  background: '🖼️ 背景',
}

function slotLabel(slot: string) {
  return SLOT_LABELS[slot] || slot
}

const slotPositions = computed(() => {
  if (!store.species?.SlotPositions) return {}
  try {
    return JSON.parse(store.species.SlotPositions)
  } catch {
    return {}
  }
})

function equippedBySlot(slot: string) {
  return store.serverPet?.Equipment?.find((eq) => eq.Slot === slot)
}

function isEquipped(decorationID: number) {
  return store.serverPet?.Equipment?.some((eq) => eq.DecorationID === decorationID) || false
}

async function handleToggleEquip(inv: PetInventory) {
  try {
    if (isEquipped(inv.DecorationID)) {
      await store.unequip(inv.Decoration.Category)
      toast.success('已卸下')
    } else {
      await store.equip(inv.DecorationID)
      toast.success('已装备')
    }
    await store.loadPet()
  } catch (e: any) {
    toast.error(e.message || '操作失败')
  }
}

async function handleUnequip(slot: string) {
  try {
    await store.unequip(slot)
    toast.success('已卸下')
  } catch (e: any) {
    toast.error(e.message || '操作失败')
  }
}

onMounted(async () => {
  await store.loadPet()
  inventory.value = await getInventory().catch(() => [])
})
</script>
