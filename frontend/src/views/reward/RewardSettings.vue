<template>
  <div class="w-full max-w-4xl mx-auto space-y-4">
    <!-- 面包屑 -->
    <div class="flex items-center gap-2 text-sm text-gray-500">
      <router-link to="/" class="hover:text-purple-600">🏠 首页</router-link>
      <span>/</span>
      <router-link to="/todos" class="hover:text-purple-600">📝 待办事项</router-link>
      <span>/</span>
      <span class="text-gray-700 font-medium">⚙️ 奖励设置</span>
    </div>

    <div class="grid grid-cols-3 gap-3">
      <div class="bg-white rounded-2xl shadow-sm border border-gray-100 p-4 text-center">
        <div class="text-2xl font-bold text-purple-600">{{ stats.fragmentTypes }}</div>
        <div class="text-xs text-gray-500 mt-1">碎片类型</div>
      </div>
      <div class="bg-white rounded-2xl shadow-sm border border-gray-100 p-4 text-center">
        <div class="text-2xl font-bold text-blue-600">{{ stats.fragmentRules }}</div>
        <div class="text-xs text-gray-500 mt-1">碎片规则</div>
      </div>
      <div class="bg-white rounded-2xl shadow-sm border border-gray-100 p-4 text-center">
        <div class="text-2xl font-bold text-pink-600">{{ stats.redemptionRules }}</div>
        <div class="text-xs text-gray-500 mt-1">兑换规则</div>
      </div>
    </div>

    <!-- 积分默认值 -->
    <div class="bg-white rounded-2xl shadow-sm border border-gray-100 p-6">
      <h2 class="text-lg font-bold mb-3">🏆 积分设置</h2>
      <div class="flex items-center gap-3">
        <span class="text-sm text-gray-600">普通待办默认积分</span>
        <input v-model.number="defaultPoints" type="number" min="0"
          class="w-24 rounded-xl border-gray-200 p-2 text-sm text-center" />
        <button @click="saveDefaultPoints"
          class="px-4 py-2 rounded-xl bg-purple-600 text-white text-sm font-medium hover:bg-purple-700">
          保存
        </button>
      </div>
    </div>

    <!-- 碎片类型 -->
    <div class="bg-white rounded-2xl shadow-sm border border-gray-100 p-6">
      <div class="flex items-center justify-between mb-4">
        <h2 class="text-lg font-bold">💎 碎片类型</h2>
        <div class="flex gap-2">
          <button @click="openAwardModal"
            class="px-3 py-1.5 rounded-lg bg-purple-50 text-purple-600 text-sm font-medium hover:bg-purple-100">
            🎁 发放
          </button>
          <button @click="openTypeModal()"
            class="px-4 py-2 rounded-xl bg-purple-600 text-white text-sm font-medium hover:bg-purple-700">
            ➕ 新建碎片
          </button>
        </div>
      </div>
      <div v-if="fragmentTypes.length === 0" class="text-center py-6 text-gray-400 text-sm">
        暂无碎片类型
      </div>
      <div v-else class="space-y-2">
        <div v-for="t in fragmentTypes" :key="t.ID"
          class="flex items-center gap-3 p-3 border border-gray-100 rounded-xl">
          <div class="w-10 h-10 rounded-full flex items-center justify-center text-lg"
            :style="{ backgroundColor: (t.Color || '#7c3aed') + '20', color: t.Color || '#7c3aed' }">
            {{ t.Icon || '💎' }}
          </div>
          <div class="flex-1">
            <div class="font-medium">{{ t.Name }}</div>
          </div>
          <button @click="openTypeModal(t)" class="text-xs text-purple-600 hover:text-purple-800 px-2">
            ✏️
          </button>
          <button @click="deleteType(t)" class="text-xs text-red-500 hover:text-red-700 px-2">
            🗑️
          </button>
        </div>
      </div>
    </div>

    <!-- 碎片规则 -->
    <div class="bg-white rounded-2xl shadow-sm border border-gray-100 p-6">
      <div class="flex items-center justify-between mb-4">
        <h2 class="text-lg font-bold">📜 碎片规则</h2>
        <button @click="openRuleModal()"
          class="px-4 py-2 rounded-xl bg-purple-600 text-white text-sm font-medium hover:bg-purple-700">
          ➕ 新建规则
        </button>
      </div>
      <div v-if="fragmentRules.length === 0" class="text-center py-6 text-gray-400 text-sm">
        暂无规则，配置后完成任务时会自动掉落碎片
      </div>
      <div v-else class="space-y-2">
        <div v-for="r in fragmentRules" :key="r.ID"
          class="flex items-center gap-3 p-3 border border-gray-100 rounded-xl">
          <div class="flex-1">
            <div class="text-sm">
              <span class="font-medium">{{ getTemplateTitle(r.TodoTemplateID) }}</span>
              <span class="text-gray-400 mx-2">→</span>
              <span class="text-purple-600 font-semibold">
                {{ getTypeName(r.FragmentTypeID) }} × {{ r.AmountPerCompletion }}
              </span>
            </div>
          </div>
          <button @click="openRuleModal(r)" class="text-xs text-purple-600 hover:text-purple-800 px-2">
            ✏️
          </button>
          <button @click="deleteRule(r)" class="text-xs text-red-500 hover:text-red-700 px-2">
            🗑️
          </button>
        </div>
      </div>
    </div>

    <!-- 兑换规则 -->
    <div class="bg-white rounded-2xl shadow-sm border border-gray-100 p-6">
      <div class="flex items-center justify-between mb-4">
        <h2 class="text-lg font-bold">🎁 兑换规则</h2>
        <button @click="openRedemptionModal()"
          class="px-4 py-2 rounded-xl bg-purple-600 text-white text-sm font-medium hover:bg-purple-700">
          ➕ 新建兑换
        </button>
      </div>
      <div v-if="redemptionRules.length === 0" class="text-center py-6 text-gray-400 text-sm">
        暂无兑换规则
      </div>
      <div v-else class="space-y-2">
        <div v-for="r in redemptionRules" :key="r.ID"
          class="flex items-center gap-3 p-3 border border-gray-100 rounded-xl">
          <div class="flex-1">
            <div class="text-sm">
              <span class="font-medium">{{ r.RewardName }}</span>
              <span class="text-gray-400 mx-2">·</span>
              <span class="text-purple-600">{{ getTypeName(r.FragmentTypeID) }}</span>
            </div>
            <div class="text-xs text-gray-500 mt-0.5">{{ formatTiers(r.Tiers) }}</div>
          </div>
          <button @click="openRedemptionModal(r)" class="text-xs text-purple-600 px-2">✏️</button>
          <button @click="deleteRedemption(r)" class="text-xs text-red-500 px-2">🗑️</button>
        </div>
      </div>
    </div>

    <!-- 兑换规则弹窗 -->
    <Modal v-model="showRedemptionModal" :title="editingRedemption ? '编辑兑换规则' : '新建兑换规则'" @confirm="saveRedemption">
      <div class="space-y-3">
        <div>
          <label class="block text-sm font-medium text-gray-700 mb-1">碎片类型</label>
          <select v-model.number="redemptionForm.FragmentTypeID"
            class="w-full rounded-xl border-gray-200 p-2.5 text-sm">
            <option :value="0">请选择</option>
            <option v-for="t in fragmentTypes" :key="t.ID" :value="t.ID">{{ t.Icon }} {{ t.Name }}</option>
          </select>
        </div>
        <div>
          <label class="block text-sm font-medium text-gray-700 mb-1">奖励名称</label>
          <input v-model="redemptionForm.RewardName" type="text" placeholder="如：奶茶券"
            class="w-full rounded-xl border-gray-200 p-2.5 text-sm" />
        </div>
        <div>
          <label class="block text-sm font-medium text-gray-700 mb-2">阶梯（碎片数 → 券张数）</label>
          <div v-for="(tier, idx) in redemptionForm.Tiers" :key="idx" class="flex items-center gap-2 mb-2">
            <input v-model.number="tier.cost" type="number" min="1"
              class="w-20 rounded-lg border-gray-200 p-2 text-sm text-center" />
            <span class="text-gray-400">个换</span>
            <input v-model.number="tier.amount" type="number" min="1"
              class="w-20 rounded-lg border-gray-200 p-2 text-sm text-center" />
            <span class="text-gray-400">张</span>
            <button @click="redemptionForm.Tiers.splice(idx, 1)" class="text-red-400 text-sm ml-auto">🗑️</button>
          </div>
          <button @click="redemptionForm.Tiers.push({ cost: 1, amount: 1 })"
            class="text-purple-600 text-sm font-medium">+ 添加档位</button>
        </div>
      </div>
    </Modal>

    <!-- 碎片类型弹窗 -->
    <Modal v-model="showTypeModal" :title="editingType ? '编辑碎片' : '新建碎片'" @confirm="saveType">
      <div class="space-y-3">
        <div>
          <label class="block text-sm font-medium text-gray-700 mb-1">名称</label>
          <input v-model="typeForm.Name" type="text" placeholder="如：奶茶碎片"
            class="w-full rounded-xl border-gray-200 p-2.5 text-sm" />
        </div>
        <div class="grid grid-cols-2 gap-3">
          <div>
            <label class="block text-sm font-medium text-gray-700 mb-1">图标</label>
            <input v-model="typeForm.Icon" type="text" placeholder="🧋"
              class="w-full rounded-xl border-gray-200 p-2.5 text-sm text-center" />
          </div>
          <div>
            <label class="block text-sm font-medium text-gray-700 mb-1">颜色</label>
            <input v-model="typeForm.Color" type="color"
              class="w-full h-[42px] rounded-xl border-gray-200 p-1 cursor-pointer" />
          </div>
        </div>
      </div>
    </Modal>

    <!-- 碎片规则弹窗 -->
    <Modal v-model="showRuleModal" :title="editingRule ? '编辑规则' : '新建规则'" @confirm="saveRule">
      <div class="space-y-3">
        <div>
          <label class="block text-sm font-medium text-gray-700 mb-1">任务模板</label>
          <select v-model.number="ruleForm.TodoTemplateID" class="w-full rounded-xl border-gray-200 p-2.5 text-sm">
            <option :value="0">请选择</option>
            <option v-for="t in templates" :key="t.ID" :value="t.ID">{{ t.Title }}</option>
          </select>
        </div>
        <div>
          <label class="block text-sm font-medium text-gray-700 mb-1">碎片类型</label>
          <select v-model.number="ruleForm.FragmentTypeID" class="w-full rounded-xl border-gray-200 p-2.5 text-sm">
            <option :value="0">请选择</option>
            <option v-for="t in fragmentTypes" :key="t.ID" :value="t.ID">{{ t.Icon }} {{ t.Name }}</option>
          </select>
        </div>
        <div>
          <label class="block text-sm font-medium text-gray-700 mb-1">每次完成掉落</label>
          <input v-model.number="ruleForm.AmountPerCompletion" type="number" min="1"
            class="w-full rounded-xl border-gray-200 p-2.5 text-sm" />
        </div>
      </div>
    </Modal>

    <!-- 发放碎片弹窗 -->
    <Modal v-model="showAwardModal" title="🎁 手动发放碎片" @confirm="handleAward">
      <div class="space-y-3">
        <div>
          <label class="block text-sm font-medium text-gray-700 mb-1">
            给孩子 <span class="text-red-500">*</span>
          </label>
          <select v-model.number="awardForm.ChildUserID" class="w-full rounded-xl border-gray-200 p-2.5 text-sm">
            <option :value="0">请选择</option>
            <option v-for="u in childUsers" :key="u.ID" :value="u.ID">
              {{ u.DisplayName }}
            </option>
          </select>
        </div>

        <div>
          <label class="block text-sm font-medium text-gray-700 mb-1">
            碎片类型 <span class="text-red-500">*</span>
          </label>
          <select v-model.number="awardForm.FragmentTypeID" class="w-full rounded-xl border-gray-200 p-2.5 text-sm">
            <option :value="0">请选择</option>
            <option v-for="t in fragmentTypes" :key="t.ID" :value="t.ID">
              {{ t.Icon }} {{ t.Name }}
            </option>
          </select>
        </div>

        <div>
          <label class="block text-sm font-medium text-gray-700 mb-1">
            数量 <span class="text-red-500">*</span>
          </label>
          <input v-model.number="awardForm.Amount" type="number" min="1"
            class="w-full rounded-xl border-gray-200 p-2.5 text-sm" />
        </div>

        <div>
          <label class="block text-sm font-medium text-gray-700 mb-1">备注</label>
          <input v-model="awardForm.Note" type="text" placeholder="例如：周末表现好"
            class="w-full rounded-xl border-gray-200 p-2.5 text-sm" />
        </div>
      </div>
    </Modal>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted, computed } from 'vue'
import Modal from '@/components/Modal.vue'
import { toast } from '@/composables/useToast'
import {
  listFragmentTypes, createFragmentType, updateFragmentType, deleteFragmentType,
  listFragmentRules, createFragmentRule, updateFragmentRule, deleteFragmentRule,
  type FragmentType, type FragmentRule, awardFragment
} from '@/api/fragment'
import {
  listRedemptionRules, createRedemptionRule, updateRedemptionRule, deleteRedemptionRule,
  type RedemptionRule, type Tier,
} from '@/api/credit'
import { getFamilySettings, updateFamilySettings } from '@/api/point'
import { listTemplates, type TodoTemplate } from '@/api/todo'
import { listUsers, type User } from '@/api/auth'

const fragmentTypes = ref<FragmentType[]>([])
const fragmentRules = ref<FragmentRule[]>([])
const templates = ref<TodoTemplate[]>([])
const defaultPoints = ref(1)
const redemptionRules = ref<RedemptionRule[]>([])

// 类型弹窗
const showTypeModal = ref(false)
const editingType = ref<FragmentType | null>(null)
const typeForm = ref({ Name: '', Icon: '💎', Color: '#7c3aed' })

// 规则弹窗
const showRuleModal = ref(false)
const editingRule = ref<FragmentRule | null>(null)
const ruleForm = ref({ TodoTemplateID: 0, FragmentTypeID: 0, AmountPerCompletion: 1 })

const stats = computed(() => ({
  fragmentTypes: fragmentTypes.value.length,
  fragmentRules: fragmentRules.value.length,
  redemptionRules: redemptionRules.value.length,
}))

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

async function saveDefaultPoints() {
  try {
    await updateFamilySettings({ DefaultPointsPerTodo: defaultPoints.value })
    toast.success('已保存')
  } catch (e: any) {
    toast.error('保存失败：' + (e.message || '未知错误'))
  }
}

function getTemplateTitle(id: number): string {
  const t = templates.value.find(t => t.ID === id)
  return t ? t.Title : '未知模板'
}

function getTypeName(id: number): string {
  const t = fragmentTypes.value.find(t => t.ID === id)
  return t ? `${t.Icon || '💎'} ${t.Name}` : '未知碎片'
}

// 类型操作
function openTypeModal(t?: FragmentType) {
  editingType.value = t || null
  typeForm.value = t
    ? { Name: t.Name, Icon: t.Icon || '💎', Color: t.Color || '#7c3aed' }
    : { Name: '', Icon: '💎', Color: '#7c3aed' }
  showTypeModal.value = true
}

async function saveType() {
  if (!typeForm.value.Name.trim()) {
    toast.warning('请输入名称')
    return
  }
  try {
    if (editingType.value) {
      await updateFragmentType(editingType.value.ID, typeForm.value)
    } else {
      await createFragmentType(typeForm.value)
    }
    showTypeModal.value = false
    await loadAll()
    toast.success('已保存')
  } catch (e: any) {
    toast.error('保存失败：' + (e.message || '未知错误'))
  }
}

async function deleteType(t: FragmentType) {
  if (!confirm(`确定删除碎片类型「${t.Name}」吗？相关的碎片流水将保留。`)) return
  try {
    await deleteFragmentType(t.ID)
    await loadAll()
    toast.success('已删除')
  } catch (e: any) {
    toast.error('删除失败：' + (e.message || '未知错误'))
  }
}

// 规则操作
function openRuleModal(r?: FragmentRule) {
  editingRule.value = r || null
  ruleForm.value = r
    ? {
      TodoTemplateID: r.TodoTemplateID,
      FragmentTypeID: r.FragmentTypeID,
      AmountPerCompletion: r.AmountPerCompletion,
    }
    : { TodoTemplateID: 0, FragmentTypeID: 0, AmountPerCompletion: 1 }
  showRuleModal.value = true
}

async function saveRule() {
  if (!ruleForm.value.TodoTemplateID || !ruleForm.value.FragmentTypeID) {
    toast.warning('请选择模板和碎片类型')
    return
  }
  try {
    if (editingRule.value) {
      await updateFragmentRule(editingRule.value.ID, ruleForm.value)
    } else {
      await createFragmentRule(ruleForm.value)
    }
    showRuleModal.value = false
    await loadAll()
    toast.success('已保存')
  } catch (e: any) {
    toast.error('保存失败：' + (e.message || '未知错误'))
  }
}

async function deleteRule(r: FragmentRule) {
  if (!confirm('确定删除该碎片规则吗？')) return
  try {
    await deleteFragmentRule(r.ID)
    await loadAll()
    toast.success('已删除')
  } catch (e: any) {
    toast.error('删除失败：' + (e.message || '未知错误'))
  }
}

// == 兑换规则相关 = =
const showRedemptionModal = ref(false)
const editingRedemption = ref<RedemptionRule | null>(null)
const redemptionForm = ref({
  FragmentTypeID: 0,
  RewardName: '',
  Tiers: [{ cost: 3, amount: 1 }, { cost: 5, amount: 2 }] as Tier[],
  Active: true,
})

function formatTiers(tiersJSON: string): string {
  try {
    const tiers = JSON.parse(tiersJSON) as Tier[]
    return tiers.map(t => `${t.cost} 个 → ${t.amount} 张`).join('、')
  } catch { return '' }
}

function openRedemptionModal(r?: RedemptionRule) {
  editingRedemption.value = r || null
  if (r) {
    let tiers: Tier[] = []
    try { tiers = JSON.parse(r.Tiers) } catch { }
    redemptionForm.value = {
      FragmentTypeID: r.FragmentTypeID,
      RewardName: r.RewardName,
      Tiers: tiers,
      Active: r.Active,
    }
  } else {
    redemptionForm.value = {
      FragmentTypeID: 0,
      RewardName: '',
      Tiers: [{ cost: 3, amount: 1 }, { cost: 5, amount: 2 }],
      Active: true,
    }
  }
  showRedemptionModal.value = true
}

async function saveRedemption() {
  if (!redemptionForm.value.FragmentTypeID || !redemptionForm.value.RewardName.trim()) {
    toast.warning('请填写完整')
    return
  }
  if (redemptionForm.value.Tiers.length === 0) {
    toast.warning('至少一个档位')
    return
  }
  try {
    if (editingRedemption.value) {
      await updateRedemptionRule(editingRedemption.value.ID, redemptionForm.value)
    } else {
      await createRedemptionRule(redemptionForm.value)
    }
    showRedemptionModal.value = false
    await loadAll()
    toast.success('已保存')
  } catch (e: any) {
    toast.error('保存失败：' + (e.message || '未知错误'))
  }
}

async function deleteRedemption(r: RedemptionRule) {
  if (!confirm(`确定删除兑换规则「${r.RewardName}」吗？`)) return
  try {
    await deleteRedemptionRule(r.ID)
    await loadAll()
    toast.success('已删除')
  } catch (e: any) {
    toast.error('删除失败：' + (e.message || '未知错误'))
  }
}

const childUsers = ref<User[]>([])
const showAwardModal = ref(false)
const awardForm = ref({
  ChildUserID: 0,
  FragmentTypeID: 0,
  Amount: 1,
  Note: '',
})

async function loadChildUsers() {
  try {
    childUsers.value = await listUsers('child')
  } catch (e) {
    console.error(e)
  }
}

function openAwardModal() {
  awardForm.value = {
    ChildUserID: 0,
    FragmentTypeID: 0,
    Amount: 1,
    Note: '',
  }
  // 默认选第一个碎片类型
  if (fragmentTypes.value.length > 0) {
    awardForm.value.FragmentTypeID = fragmentTypes.value[0].ID
  }
  showAwardModal.value = true
}

async function handleAward() {
  if (!awardForm.value.ChildUserID) {
    toast.warning('请选择孩子')
    return
  }
  if (!awardForm.value.FragmentTypeID) {
    toast.warning('请选择碎片类型')
    return
  }
  if (awardForm.value.Amount <= 0) {
    toast.warning('数量必须大于 0')
    return
  }
  try {
    await awardFragment(awardForm.value)
    const childName = childUsers.value.find(u => u.ID === awardForm.value.ChildUserID)?.DisplayName || ''
    const typeName = fragmentTypes.value.find(t => t.ID === awardForm.value.FragmentTypeID)?.Name || ''
    toast.success(`已给 ${childName} 发放 ${awardForm.value.Amount} 个${typeName}`)
    showAwardModal.value = false
  } catch (e: any) {
    toast.error('发放失败：' + (e.message || '未知错误'))
  }
}

onMounted(async () => {
  await Promise.all([loadAll(), loadChildUsers()])
})
</script>