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

    <!-- 积分默认值 -->
    <div class="bg-white rounded-2xl shadow-sm border border-gray-100 p-6">
      <h2 class="text-lg font-bold mb-3">🏆 积分设置</h2>
      <div class="flex items-center gap-3">
        <span class="text-sm text-gray-600">普通待办默认积分</span>
        <input
          v-model.number="defaultPoints"
          type="number"
          min="0"
          class="w-24 rounded-xl border-gray-200 p-2 text-sm text-center"
        />
        <button
          @click="saveDefaultPoints"
          class="px-4 py-2 rounded-xl bg-purple-600 text-white text-sm font-medium hover:bg-purple-700"
        >
          保存
        </button>
      </div>
    </div>

    <!-- 碎片类型 -->
    <div class="bg-white rounded-2xl shadow-sm border border-gray-100 p-6">
      <div class="flex items-center justify-between mb-4">
        <h2 class="text-lg font-bold">💎 碎片类型</h2>
        <button
          @click="openTypeModal()"
          class="px-4 py-2 rounded-xl bg-purple-600 text-white text-sm font-medium hover:bg-purple-700"
        >
          ➕ 新建碎片
        </button>
      </div>
      <div v-if="fragmentTypes.length === 0" class="text-center py-6 text-gray-400 text-sm">
        暂无碎片类型
      </div>
      <div v-else class="space-y-2">
        <div
          v-for="t in fragmentTypes"
          :key="t.ID"
          class="flex items-center gap-3 p-3 border border-gray-100 rounded-xl"
        >
          <div
            class="w-10 h-10 rounded-full flex items-center justify-center text-lg"
            :style="{ backgroundColor: (t.Color || '#7c3aed') + '20', color: t.Color || '#7c3aed' }"
          >
            {{ t.Icon || '💎' }}
          </div>
          <div class="flex-1">
            <div class="font-medium">{{ t.Name }}</div>
          </div>
          <button
            @click="openTypeModal(t)"
            class="text-xs text-purple-600 hover:text-purple-800 px-2"
          >
            ✏️
          </button>
          <button
            @click="deleteType(t)"
            class="text-xs text-red-500 hover:text-red-700 px-2"
          >
            🗑️
          </button>
        </div>
      </div>
    </div>

    <!-- 碎片规则 -->
    <div class="bg-white rounded-2xl shadow-sm border border-gray-100 p-6">
      <div class="flex items-center justify-between mb-4">
        <h2 class="text-lg font-bold">📜 碎片规则</h2>
        <button
          @click="openRuleModal()"
          class="px-4 py-2 rounded-xl bg-purple-600 text-white text-sm font-medium hover:bg-purple-700"
        >
          ➕ 新建规则
        </button>
      </div>
      <div v-if="fragmentRules.length === 0" class="text-center py-6 text-gray-400 text-sm">
        暂无规则，配置后完成任务时会自动掉落碎片
      </div>
      <div v-else class="space-y-2">
        <div
          v-for="r in fragmentRules"
          :key="r.ID"
          class="flex items-center gap-3 p-3 border border-gray-100 rounded-xl"
        >
          <div class="flex-1">
            <div class="text-sm">
              <span class="font-medium">{{ getTemplateTitle(r.TodoTemplateID) }}</span>
              <span class="text-gray-400 mx-2">→</span>
              <span class="text-purple-600 font-semibold">
                {{ getTypeName(r.FragmentTypeID) }} × {{ r.AmountPerCompletion }}
              </span>
            </div>
          </div>
          <button
            @click="openRuleModal(r)"
            class="text-xs text-purple-600 hover:text-purple-800 px-2"
          >
            ✏️
          </button>
          <button
            @click="deleteRule(r)"
            class="text-xs text-red-500 hover:text-red-700 px-2"
          >
            🗑️
          </button>
        </div>
      </div>
    </div>

    <!-- 碎片类型弹窗 -->
    <Modal v-model="showTypeModal" :title="editingType ? '编辑碎片' : '新建碎片'" @confirm="saveType">
      <div class="space-y-3">
        <div>
          <label class="block text-sm font-medium text-gray-700 mb-1">名称</label>
          <input
            v-model="typeForm.Name"
            type="text"
            placeholder="如：奶茶碎片"
            class="w-full rounded-xl border-gray-200 p-2.5 text-sm"
          />
        </div>
        <div class="grid grid-cols-2 gap-3">
          <div>
            <label class="block text-sm font-medium text-gray-700 mb-1">图标</label>
            <input v-model="typeForm.Icon" type="text" placeholder="🧋" class="w-full rounded-xl border-gray-200 p-2.5 text-sm text-center" />
          </div>
          <div>
            <label class="block text-sm font-medium text-gray-700 mb-1">颜色</label>
            <input v-model="typeForm.Color" type="color" class="w-full h-[42px] rounded-xl border-gray-200 p-1 cursor-pointer" />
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
          <input v-model.number="ruleForm.AmountPerCompletion" type="number" min="1" class="w-full rounded-xl border-gray-200 p-2.5 text-sm" />
        </div>
      </div>
    </Modal>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue'
import Modal from '@/components/Modal.vue'
import { toast } from '@/composables/useToast'
import {
  listFragmentTypes, createFragmentType, updateFragmentType, deleteFragmentType,
  listFragmentRules, createFragmentRule, updateFragmentRule, deleteFragmentRule,
  type FragmentType, type FragmentRule,
} from '@/api/fragment'
import { getFamilySettings, updateFamilySettings } from '@/api/point'
import { listTemplates, type TodoTemplate } from '@/api/todo'

const fragmentTypes = ref<FragmentType[]>([])
const fragmentRules = ref<FragmentRule[]>([])
const templates = ref<TodoTemplate[]>([])
const defaultPoints = ref(1)

// 类型弹窗
const showTypeModal = ref(false)
const editingType = ref<FragmentType | null>(null)
const typeForm = ref({ Name: '', Icon: '💎', Color: '#7c3aed' })

// 规则弹窗
const showRuleModal = ref(false)
const editingRule = ref<FragmentRule | null>(null)
const ruleForm = ref({ TodoTemplateID: 0, FragmentTypeID: 0, AmountPerCompletion: 1 })

async function loadAll() {
  try {
    const [types, rules, tpls, settings] = await Promise.all([
      listFragmentTypes(),
      listFragmentRules(),
      listTemplates(),
      getFamilySettings(),
    ])
    fragmentTypes.value = types
    fragmentRules.value = rules
    templates.value = tpls
    defaultPoints.value = settings.DefaultPointsPerTodo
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

onMounted(loadAll)
</script>