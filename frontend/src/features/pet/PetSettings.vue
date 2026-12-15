<template>
  <div class="max-w-4xl mx-auto p-4 space-y-6">
    <div class="flex items-center gap-2 text-sm text-gray-500">
      <router-link to="/settings" class="hover:text-purple-600">⚙️ 设置</router-link>
      <span>/</span>
      <span class="text-gray-700 font-medium">🐱 宠物设置</span>
    </div>

    <!-- 品种管理 -->
    <div class="bg-white rounded-2xl p-4">
      <div class="flex justify-between items-center mb-3">
        <h2 class="font-bold">🐱 品种</h2>
        <button
          class="px-3 py-1.5 rounded-lg bg-purple-600 text-white text-sm font-medium hover:bg-purple-700"
          @click="openSpeciesModal()"
        >
          ➕ 新建品种
        </button>
      </div>

      <div v-if="speciesList.length === 0" class="text-center py-6 text-gray-400 text-sm">
        还没有品种，点"新建品种"添加
      </div>

      <div v-else class="space-y-2">
        <div
          v-for="s in speciesList"
          :key="s.ID"
          class="flex items-center gap-3 p-3 border border-gray-100 rounded-xl"
        >
          <img v-if="s.ThumbnailURL" :src="s.ThumbnailURL" class="w-10 h-10 object-contain" />
          <div v-else class="w-10 h-10 flex items-center justify-center text-2xl">
            {{ s.FallbackEmoji }}
          </div>
          <div class="flex-1">
            <div class="font-medium">
              {{ s.Name }}
              <span class="text-xs text-gray-400">({{ s.Code }})</span>
              <span v-if="!s.Active" class="text-xs text-red-500 ml-1">已停用</span>
            </div>
            <div class="text-xs text-gray-500">
              {{ s.UnlockCost === 0 ? '免费' : `${s.UnlockCost} 积分` }}
            </div>
          </div>
          <button class="text-purple-600 text-sm px-2" @click="openSpeciesModal(s)">✏️</button>
          <button class="text-red-500 text-sm px-2" @click="handleDeleteSpecies(s)">🗑️</button>
        </div>
      </div>
    </div>

    <!-- 装饰管理 -->
    <div class="bg-white rounded-2xl p-4">
      <div class="flex justify-between items-center mb-3">
        <h2 class="font-bold">🎨 装饰</h2>
        <button
          class="px-3 py-1.5 rounded-lg bg-purple-600 text-white text-sm font-medium hover:bg-purple-700"
          @click="openDecorationModal()"
        >
          ➕ 新建装饰
        </button>
      </div>

      <div v-if="decorationList.length === 0" class="text-center py-6 text-gray-400 text-sm">
        还没有装饰
      </div>

      <div v-else class="grid grid-cols-2 sm:grid-cols-3 gap-3">
        <div v-for="d in decorationList" :key="d.ID" class="border border-gray-100 rounded-xl p-3">
          <img :src="d.ImageURL" class="w-full aspect-square object-contain mb-2" />
          <div class="text-sm font-medium truncate">{{ d.Name }}</div>
          <div class="text-xs text-gray-500">{{ d.Category }} · Lv.{{ d.UnlockLevel }}</div>
          <div class="text-xs text-purple-600">{{ d.UnlockCost }} 积分</div>
          <div class="flex gap-1 mt-2">
            <button class="text-purple-600 text-xs flex-1" @click="openDecorationModal(d)">
              ✏️ 编辑
            </button>
            <button class="text-red-500 text-xs flex-1" @click="handleDeleteDecoration(d)">
              🗑️ 删除
            </button>
          </div>
        </div>
      </div>
    </div>

    <!-- 品种弹窗 -->
    <Modal
      v-model="showSpeciesModal"
      :title="editingSpecies ? '编辑品种' : '新建品种'"
      @confirm="saveSpecies"
    >
      <div class="space-y-3">
        <div>
          <label class="block text-sm font-medium text-gray-700 mb-1">Code（唯一标识）</label>
          <input
            v-model="speciesForm.Code"
            placeholder="如 cat"
            class="w-full rounded-xl border-gray-200 p-2.5 text-sm"
            :disabled="!!editingSpecies"
          />
        </div>
        <div>
          <label class="block text-sm font-medium text-gray-700 mb-1">名称</label>
          <input
            v-model="speciesForm.Name"
            placeholder="如 小猫"
            class="w-full rounded-xl border-gray-200 p-2.5 text-sm"
          />
        </div>
        <div>
          <label class="block text-sm font-medium text-gray-700 mb-1">描述</label>
          <input
            v-model="speciesForm.Description"
            class="w-full rounded-xl border-gray-200 p-2.5 text-sm"
          />
        </div>
        <div>
          <label class="block text-sm font-medium text-gray-700 mb-1">缩略图 URL</label>
          <input
            v-model="speciesForm.ThumbnailURL"
            class="w-full rounded-xl border-gray-200 p-2.5 text-sm"
          />
        </div>
        <div>
          <label class="block text-sm font-medium text-gray-700 mb-1">降级 Emoji</label>
          <input
            v-model="speciesForm.FallbackEmoji"
            class="w-full rounded-xl border-gray-200 p-2.5 text-sm"
          />
        </div>
        <div>
          <label class="block text-sm font-medium text-gray-700 mb-1">解锁积分</label>
          <input
            v-model.number="speciesForm.UnlockCost"
            type="number"
            class="w-full rounded-xl border-gray-200 p-2.5 text-sm"
          />
        </div>
        <div>
          <label class="block text-sm font-medium text-gray-700 mb-1">动画配置（JSON）</label>
          <textarea
            v-model="speciesForm.AnimationConfig"
            class="w-full rounded-xl border-gray-200 p-2.5 text-xs font-mono"
            rows="4"
            placeholder='{"idle":{"frames":4,"fps":8,"url":"/pets/cat/idle/","loop":true}}'
          />
        </div>
        <div>
          <label class="block text-sm font-medium text-gray-700 mb-1">槽位坐标（JSON）</label>
          <textarea
            v-model="speciesForm.SlotPositions"
            class="w-full rounded-xl border-gray-200 p-2.5 text-xs font-mono"
            rows="4"
            placeholder='{"hat":{"top":"5%","left":"50%","width":"30%"}}'
          />
        </div>
        <div class="flex items-center gap-2">
          <input v-model="speciesForm.Active" type="checkbox" class="rounded" />
          <span class="text-sm text-gray-700">启用</span>
        </div>
      </div>
    </Modal>

    <!-- 装饰弹窗 -->
    <Modal
      v-model="showDecorationModal"
      :title="editingDecoration ? '编辑装饰' : '新建装饰'"
      @confirm="saveDecoration"
    >
      <div class="space-y-3">
        <div>
          <label class="block text-sm font-medium text-gray-700 mb-1">Code</label>
          <input
            v-model="decorationForm.Code"
            class="w-full rounded-xl border-gray-200 p-2.5 text-sm"
            :disabled="!!editingDecoration"
          />
        </div>
        <div>
          <label class="block text-sm font-medium text-gray-700 mb-1">名称</label>
          <input
            v-model="decorationForm.Name"
            class="w-full rounded-xl border-gray-200 p-2.5 text-sm"
          />
        </div>
        <div>
          <label class="block text-sm font-medium text-gray-700 mb-1">分类</label>
          <select
            v-model="decorationForm.Category"
            class="w-full rounded-xl border-gray-200 p-2.5 text-sm"
          >
            <option value="hat">🎩 帽子</option>
            <option value="glasses">👓 眼镜</option>
            <option value="scarf">🧣 围巾</option>
            <option value="handheld">🎁 手持</option>
            <option value="background">🖼️ 背景</option>
          </select>
        </div>
        <div>
          <label class="block text-sm font-medium text-gray-700 mb-1">图片 URL</label>
          <input
            v-model="decorationForm.ImageURL"
            class="w-full rounded-xl border-gray-200 p-2.5 text-sm"
          />
        </div>
        <div>
          <label class="block text-sm font-medium text-gray-700 mb-1">价格（积分）</label>
          <input
            v-model.number="decorationForm.UnlockCost"
            type="number"
            class="w-full rounded-xl border-gray-200 p-2.5 text-sm"
          />
        </div>
        <div>
          <label class="block text-sm font-medium text-gray-700 mb-1">需要等级</label>
          <input
            v-model.number="decorationForm.UnlockLevel"
            type="number"
            min="1"
            class="w-full rounded-xl border-gray-200 p-2.5 text-sm"
          />
        </div>
        <div class="flex items-center gap-2">
          <input v-model="decorationForm.Active" type="checkbox" class="rounded" />
          <span class="text-sm text-gray-700">启用</span>
        </div>
      </div>
    </Modal>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue'
import Modal from '@/components/ui/Modal.vue'
import {
  adminListSpecies,
  adminCreateSpecies,
  adminUpdateSpecies,
  adminDeleteSpecies,
  adminListDecorations,
  adminCreateDecoration,
  adminUpdateDecoration,
  adminDeleteDecoration,
  type PetSpecies,
  type PetDecoration,
} from '@/api/pet'
import { toast } from '@/composables/useToast'

const speciesList = ref<PetSpecies[]>([])
const decorationList = ref<PetDecoration[]>([])

const showSpeciesModal = ref(false)
const editingSpecies = ref<PetSpecies | null>(null)
const speciesForm = ref({
  Code: '',
  Name: '',
  Description: '',
  AnimationConfig: '',
  SlotPositions: '',
  ThumbnailURL: '',
  FallbackEmoji: '🐱',
  UnlockCost: 0,
  Active: true,
})

const showDecorationModal = ref(false)
const editingDecoration = ref<PetDecoration | null>(null)
const decorationForm = ref({
  Code: '',
  Name: '',
  Category: 'hat',
  ImageURL: '',
  UnlockCost: 0,
  UnlockLevel: 1,
  Active: true,
})

async function loadAll() {
  speciesList.value = await adminListSpecies()
  decorationList.value = await adminListDecorations()
}

function openSpeciesModal(s?: PetSpecies) {
  editingSpecies.value = s || null
  if (s) {
    speciesForm.value = {
      Code: s.Code,
      Name: s.Name,
      Description: s.Description,
      AnimationConfig: s.AnimationConfig,
      SlotPositions: s.SlotPositions,
      ThumbnailURL: s.ThumbnailURL,
      FallbackEmoji: s.FallbackEmoji,
      UnlockCost: s.UnlockCost,
      Active: s.Active,
    }
  } else {
    speciesForm.value = {
      Code: '',
      Name: '',
      Description: '',
      AnimationConfig: '{"idle":{"frames":4,"fps":8,"url":"/pets/cat/idle/","loop":true}}',
      SlotPositions: '{"hat":{"top":"5%","left":"50%","width":"30%"}}',
      ThumbnailURL: '',
      FallbackEmoji: '🐱',
      UnlockCost: 0,
      Active: true,
    }
  }
  showSpeciesModal.value = true
}

async function saveSpecies() {
  try {
    if (editingSpecies.value) {
      await adminUpdateSpecies(editingSpecies.value.ID, speciesForm.value)
      toast.success('已更新')
    } else {
      await adminCreateSpecies(speciesForm.value)
      toast.success('已创建')
    }
    showSpeciesModal.value = false
    await loadAll()
  } catch (e: any) {
    toast.error(e.message || '保存失败')
  }
}

async function handleDeleteSpecies(s: PetSpecies) {
  if (!confirm(`确定删除「${s.Name}」吗？`)) return
  try {
    await adminDeleteSpecies(s.ID)
    toast.success('已删除')
    await loadAll()
  } catch (e: any) {
    toast.error(e.message || '删除失败')
  }
}

function openDecorationModal(d?: PetDecoration) {
  editingDecoration.value = d || null
  if (d) {
    decorationForm.value = {
      Code: d.Code,
      Name: d.Name,
      Category: d.Category,
      ImageURL: d.ImageURL,
      UnlockCost: d.UnlockCost,
      UnlockLevel: d.UnlockLevel,
      Active: true,
    }
  } else {
    decorationForm.value = {
      Code: '',
      Name: '',
      Category: 'hat',
      ImageURL: '',
      UnlockCost: 0,
      UnlockLevel: 1,
      Active: true,
    }
  }
  showDecorationModal.value = true
}

async function saveDecoration() {
  try {
    if (editingDecoration.value) {
      await adminUpdateDecoration(editingDecoration.value.ID, decorationForm.value)
      toast.success('已更新')
    } else {
      await adminCreateDecoration(decorationForm.value)
      toast.success('已创建')
    }
    showDecorationModal.value = false
    await loadAll()
  } catch (e: any) {
    toast.error(e.message || '保存失败')
  }
}

async function handleDeleteDecoration(d: PetDecoration) {
  if (!confirm(`确定删除「${d.Name}」吗？`)) return
  try {
    await adminDeleteDecoration(d.ID)
    toast.success('已删除')
    await loadAll()
  } catch (e: any) {
    toast.error(e.message || '删除失败')
  }
}

onMounted(loadAll)
</script>
