<template>
  <div class="w-full max-w-4xl mx-auto space-y-4">
    <!-- 面包屑 -->
    <div class="flex items-center gap-2 text-sm text-gray-500">
      <router-link to="/" class="hover:text-purple-600"> 🏠 首页 </router-link>
      <span>/</span>
      <router-link to="/todos" class="hover:text-purple-600"> 📝 待办事项 </router-link>
      <span>/</span>
      <span class="text-gray-700 font-medium">⚙️ 奖励设置</span>
    </div>

    <div v-if="loading" class="text-center py-12 text-gray-400">加载中...</div>

    <template v-else>
      <RewardStatsCards :stats="stats" />
      <PointsSettings :default-points="defaultPoints" @saved="onPointsSaved" />

      <FragmentTypeSection
        :types="fragmentTypes"
        @open-modal="openTypeModal"
        @open-award="openAwardModal"
        @changed="loadAll"
      />

      <FragmentRuleSection
        :rules="fragmentRules"
        :types="fragmentTypes"
        :templates="templates"
        @open-modal="openRuleModal"
        @changed="loadAll"
      />

      <RedemptionRuleSection
        :rules="redemptionRules"
        :types="fragmentTypes"
        @open-modal="openRedemptionModal"
        @open-award="openAwardCreditModal"
        @changed="loadAll"
      />
    </template>

    <!-- Modal 们 -->
    <FragmentTypeModal v-model="showTypeModal" :type-data="editingType" @success="loadAll" />

    <FragmentRuleModal
      v-model="showRuleModal"
      :rule-data="editingRule"
      :types="fragmentTypes"
      :templates="templates"
      @success="loadAll"
    />

    <RedemptionRuleModal
      v-model="showRedemptionModal"
      :rule-data="editingRedemption"
      :types="fragmentTypes"
      @success="loadAll"
    />

    <AwardFragmentModal
      v-model="showAwardModal"
      :types="fragmentTypes"
      :child-users="childUsers"
      @success="loadAll"
    />

    <AwardCreditModal
      v-model="showAwardCreditModal"
      :rules="redemptionRules"
      :child-users="childUsers"
      @success="loadAll"
    />
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import { useAuthStore } from '@/stores/auth'
import { toast } from '@/composables/useToast'

import RewardStatsCards from './components/RewardStatsCards.vue'
import PointsSettings from './components/PointsSettings.vue'
import FragmentTypeSection from './components/FragmentTypeSection.vue'
import FragmentRuleSection from './components/FragmentRuleSection.vue'
import RedemptionRuleSection from './components/RedemptionRuleSection.vue'

import FragmentTypeModal from './components/modals/FragmentTypeModal.vue'
import FragmentRuleModal from './components/modals/FragmentRuleModal.vue'
import RedemptionRuleModal from './components/modals/RedemptionRuleModal.vue'
import AwardFragmentModal from './components/modals/AwardFragmentModal.vue'
import AwardCreditModal from './components/modals/AwardCreditModal.vue'

import {
  listFragmentTypes,
  listFragmentRules,
  type FragmentType,
  type FragmentRule,
} from '@/api/fragment'
import { listRedemptionRules, type RedemptionRule } from '@/api/credit'
import { getFamilySettings } from '@/api/setting'
import { listTemplates, type TodoTemplate } from '@/api/todo'
import { listUsers, type User } from '@/api/auth'

const router = useRouter()
const auth = useAuthStore()

// ===== 数据 =====
const loading = ref(true)
const fragmentTypes = ref<FragmentType[]>([])
const fragmentRules = ref<FragmentRule[]>([])
const redemptionRules = ref<RedemptionRule[]>([])
const templates = ref<TodoTemplate[]>([])
const defaultPoints = ref(1)
const childUsers = ref<User[]>([])

// ===== Modal 状态 =====
const showTypeModal = ref(false)
const editingType = ref<FragmentType | null>(null)

const showRuleModal = ref(false)
const editingRule = ref<FragmentRule | null>(null)

const showRedemptionModal = ref(false)
const editingRedemption = ref<RedemptionRule | null>(null)

const showAwardModal = ref(false)
const showAwardCreditModal = ref(false)

const stats = computed(() => ({
  fragmentTypes: fragmentTypes.value.length,
  fragmentRules: fragmentRules.value.length,
  redemptionRules: redemptionRules.value.length,
}))

// ===== 数据加载 =====
async function loadAll() {
  try {
    const [types, rules, tpls, settings, redemptions] = await Promise.all([
      listFragmentTypes(),
      listFragmentRules(),
      listTemplates(),
      getFamilySettings(),
      listRedemptionRules(),
    ])
    fragmentTypes.value = types
    fragmentRules.value = rules
    templates.value = tpls
    defaultPoints.value = settings.DefaultPointsPerTodo
    redemptionRules.value = redemptions
  } catch (e: any) {
    toast.error('加载失败：' + (e.message || '未知错误'))
  }
}

async function loadChildUsers() {
  try {
    childUsers.value = await listUsers('child')
  } catch (e: any) {
    toast.warning('加载孩子列表失败：' + (e.message || '未知错误'))
  }
}

function onPointsSaved(value: number) {
  defaultPoints.value = value
}

// ===== 打开 Modal（新建不传参，编辑传当前项）=====
function openTypeModal(t?: FragmentType) {
  editingType.value = t || null
  showTypeModal.value = true
}

function openRuleModal(r?: FragmentRule) {
  editingRule.value = r || null
  showRuleModal.value = true
}

function openRedemptionModal(r?: RedemptionRule) {
  editingRedemption.value = r || null
  showRedemptionModal.value = true
}

async function openAwardModal() {
  // 首次打开如果孩子列表为空，先拉一次（防止直接进发碎片时下拉空）
  if (childUsers.value.length === 0) {
    await loadChildUsers()
  }
  showAwardModal.value = true
}

async function openAwardCreditModal() {
  if (childUsers.value.length === 0) {
    await loadChildUsers()
  }
  showAwardCreditModal.value = true
}

// ===== 初始化 =====
onMounted(async () => {
  if (!auth.hasPermission('reward:manage')) {
    toast.error('无权限访问奖励设置')
    router.replace('/')
    return
  }
  try {
    await Promise.all([loadAll(), loadChildUsers()])
  } finally {
    loading.value = false
  }
})
</script>
