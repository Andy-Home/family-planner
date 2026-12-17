<template>
  <Modal v-model="visible" title="📋 批量导入作业" width="max-w-3xl" @confirm="handleSave">
    <div class="space-y-5">
      <!-- 1. 公共配置区 -->
      <div class="bg-gray-50 rounded-xl p-4 space-y-4 border border-gray-100">
        <div>
          <label class="block text-xs font-medium text-gray-500 mb-1"
            >科目/主标题 <span class="text-red-500">*</span></label
          >
          <input
            v-model="form.Title"
            type="text"
            placeholder="如：语文作业、数学作业"
            class="w-full rounded-lg border-gray-200 focus:border-purple-400 p-2 text-sm"
          />
        </div>

        <div class="grid grid-cols-2 sm:grid-cols-12 gap-3 items-start">
          <!-- 分配 -->
          <div class="col-span-1 sm:col-span-2 min-w-0">
            <label class="block text-xs font-medium text-gray-500 mb-1">分配给</label>
            <select
              v-model.number="form.AssigneeID"
              class="w-full rounded-lg border-gray-200 p-2 text-xs"
            >
              <option v-for="u in users" :key="u.ID" :value="u.ID">{{ u.DisplayName }}</option>
            </select>
          </div>
          <!-- 优先级 -->
          <div class="col-span-1 sm:col-span-3 min-w-0">
            <label class="block text-xs font-medium text-gray-500 mb-1">优先级</label>
            <select
              v-model.number="form.Priority"
              class="w-full min-w-0 whitespace-nowrap rounded-lg border-gray-200 p-2 text-xs"
            >
              <option v-for="p in PRIORITIES" :key="p.value" :value="p.value">{{ p.name }}</option>
            </select>
          </div>
          <!-- 分类 -->
          <div class="col-span-1 sm:col-span-2 min-w-0">
            <label class="block text-xs font-medium text-gray-500 mb-1">分类</label>
            <select
              v-model.number="form.CategoryID"
              class="w-full rounded-lg border-gray-200 p-2 text-xs"
            >
              <option :value="0">无分类</option>
              <option v-for="c in todoStore.categories" :key="c.ID" :value="c.ID">
                {{ c.Name }}
              </option>
            </select>
          </div>
          <!-- 截止日期 -->
          <div class="col-span-1 sm:col-span-5 min-w-0">
            <label class="block text-xs font-medium text-gray-500 mb-1">截止日期</label>
            <DatePicker v-model="form.DueDate" size="sm" class="w-full" />
          </div>
        </div>

        <!-- 标签 -->
        <div>
          <label class="block text-xs font-medium text-gray-500 mb-1">标签</label>
          <div class="flex flex-wrap gap-1.5">
            <button
              v-for="tag in todoStore.tags"
              :key="tag.ID"
              type="button"
              :class="[
                'text-xs px-2 py-1 rounded-full border transition',
                form.TagIDs.includes(tag.ID)
                  ? 'bg-purple-600 text-white border-purple-600'
                  : 'bg-white text-gray-600 border-gray-200',
              ]"
              @click="toggleTag(tag.ID)"
            >
              #{{ tag.Name }}
            </button>
          </div>
        </div>
      </div>

      <!-- 2. 文本输入与解析 -->
      <div>
        <div class="flex items-center justify-between mb-1">
          <label class="block text-xs font-medium text-gray-500">粘贴微信群原文</label>
          <button
            class="text-xs text-purple-600 hover:text-purple-700 font-medium"
            @click="handleParse"
          >
            🪄 一键解析
          </button>
        </div>
        <textarea
          v-model="rawText"
          rows="5"
          placeholder="请粘贴作业文本，系统会自动按 1. / 1、/ (1) 或换行符为您拆分..."
          class="w-full rounded-xl border-gray-200 focus:border-purple-400 p-3 text-sm resize-none"
        ></textarea>
      </div>

      <!-- 3. 解析结果预览（可编辑） -->
      <div v-if="parsedItems.length > 0" class="space-y-2">
        <div class="text-xs font-medium text-gray-500 flex justify-between">
          <span>解析出 {{ parsedItems.length }} 项任务（可双击编辑）</span>
          <button class="text-red-400 hover:text-red-500" @click="parsedItems = []">清空</button>
        </div>
        <div class="max-h-60 overflow-y-auto space-y-2 pr-1">
          <div
            v-for="(_, idx) in parsedItems"
            :key="idx"
            class="flex items-start gap-2 p-2 bg-white rounded-lg border border-gray-100 group"
          >
            <span class="text-gray-400 text-xs mt-2 w-4 text-center">{{ idx + 1 }}</span>
            <input
              v-model="parsedItems[idx]"
              class="flex-1 text-sm border-transparent hover:border-gray-200 focus:border-purple-400 rounded bg-transparent p-1 transition"
            />
            <button
              class="text-red-400 opacity-0 group-hover:opacity-100 transition px-1 mt-1"
              @click="parsedItems.splice(idx, 1)"
            >
              ✕
            </button>
          </div>
        </div>
      </div>
    </div>
  </Modal>
</template>

<script setup lang="ts">
import { ref, watch } from 'vue'
import Modal from '@/components/ui/Modal.vue'
import DatePicker from '@/components/ui/DatePicker.vue'
import { useTodoStore } from '@/stores/todo'
import { listUsers, type User } from '@/api/auth'
import { createTodo } from '@/api/todo'
import { toast } from '@/composables/useToast'
import { PRIORITIES } from '@/utils/priority'
import { formatMonthDay } from '@/utils/date'

const props = defineProps<{
  modelValue: boolean
  defaultAssigneeID?: number
}>()

const emit = defineEmits<{
  (e: 'update:modelValue', v: boolean): void
  (e: 'success'): void
}>()

const visible = ref(props.modelValue)
watch(
  () => props.modelValue,
  (v) => (visible.value = v),
)
watch(visible, (v) => emit('update:modelValue', v))

const todoStore = useTodoStore()
const users = ref<User[]>([])

const rawText = ref('')
const parsedItems = ref<string[]>([])

const form = ref({
  Title: '',
  AssigneeID: props.defaultAssigneeID || 0,
  Priority: 3, // 默认重要不紧急
  CategoryID: 0,
  DueDate: new Date().toISOString().split('T')[0],
  StartDate: new Date().toISOString().split('T')[0],
  TagIDs: [] as number[],
})

// 加载成员
const loadUsers = async () => {
  try {
    users.value = await listUsers()
    // 如果没有传入默认分配人，优先选择 Child 角色的用户
    if (!props.defaultAssigneeID) {
      const childUser = users.value.find((u) => u.Role === 'child')
      if (childUser) {
        form.value.AssigneeID = childUser.ID
      } else if (users.value.length > 0) {
        // 兜底：没有 Child 角色时选择第一个用户
        form.value.AssigneeID = users.value[0].ID
      }
    }
  } catch (e) {
    console.error(e)
  }
}

// 初始化依赖
watch(visible, async (v) => {
  if (v) {
    if (users.value.length === 0) await loadUsers()
    // 自动填入默认科目
    if (!form.value.Title) {
      form.value.Title = formatMonthDay(new Date()) + '作业'
    }

    if (form.value.CategoryID === 0 && todoStore.categories.length > 0) {
      const studyCategory = todoStore.categories.find((c) => c.Name === '学习')
      if (studyCategory) {
        form.value.CategoryID = studyCategory.ID
      }
    }
  }
})

const toggleTag = (id: number) => {
  const idx = form.value.TagIDs.indexOf(id)
  if (idx >= 0) form.value.TagIDs.splice(idx, 1)
  else form.value.TagIDs.push(id)
}

// ⬇️ 核心：正则解析逻辑
const handleParse = () => {
  if (!rawText.value.trim()) {
    toast.warning('请先粘贴作业文本')
    return
  }

  const text = rawText.value.replace(/\r\n/g, '\n').trim()

  // 匹配：行首的 1、 1. (1) 或者 中文数字 一、 等
  // 正则说明：(?:\n|^) 匹配换行或开头；\s* 允许有空格；数字+标点 匹配序号
  const regex = /(?:\n|^)\s*(?:\d+[、.．]|[一二三四五六七八九十]+、|\(\d+\)|（\d+）)\s*/g

  // 按正则切分
  let parts = text
    .split(regex)
    .map((s) => s.trim())
    .filter((s) => s.length > 0)

  // 如果切分出来的数量 <= 1，说明没有规整的标号，退化为按换行符切分
  if (parts.length <= 1) {
    parts = text
      .split('\n')
      .map((s) => s.trim())
      .filter((s) => s.length > 0)
  }

  parsedItems.value = parts
  toast.success(`成功解析出 ${parts.length} 项任务`)
}

// 保存
const saving = ref(false)
const handleSave = async () => {
  if (!form.value.Title.trim()) return toast.warning('请输入科目名称')
  if (!form.value.AssigneeID) return toast.warning('请选择分配对象')
  if (parsedItems.value.length === 0) return toast.warning('请先解析或手动添加任务项')

  saving.value = true
  try {
    // 调用原有的 createTodo 接口，把数组映射成 Items
    await createTodo({
      Title: form.value.Title.trim(),
      Description: `通过批量导入功能创建`,
      Priority: form.value.Priority,
      CategoryID: form.value.CategoryID,
      DueDate: form.value.DueDate ? new Date(form.value.DueDate + 'T12:00:00').toISOString() : null,
      StartDate: form.value.StartDate
        ? new Date(form.value.StartDate + 'T00:00:00').toISOString()
        : null,
      AssigneeID: form.value.AssigneeID,
      TagIDs: form.value.TagIDs,
      PointsPerCompletion: Math.max(1, parsedItems.value.length),
      TodoType: 'normal',
      Items: parsedItems.value.map((t) => ({ Title: t })),
    })

    toast.success('批量作业创建成功')
    visible.value = false
    emit('success')

    // 重置表单
    rawText.value = ''
    parsedItems.value = []
    form.value.Title = '今日作业'
  } catch (error: any) {
    toast.error('创建失败：' + (error.message || '未知错误'))
  } finally {
    saving.value = false
  }
}
</script>
