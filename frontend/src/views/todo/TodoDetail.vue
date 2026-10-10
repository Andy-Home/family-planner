<template>
  <div class="w-full max-w-4xl mx-auto space-y-4">
    <!-- 面包屑 -->
    <div class="flex items-center gap-2 text-sm text-gray-500">
      <router-link to="/" class="hover:text-purple-600">🏠 首页</router-link>
      <span>/</span>
      <router-link to="/todos" class="hover:text-purple-600">📝 待办事项</router-link>
      <span>/</span>
      <span class="text-gray-700 font-medium">{{ isNew ? '新建' : '详情' }}</span>
    </div>

    <!-- 顶部操作栏 -->
    <div
      class="bg-white rounded-2xl shadow-sm border border-gray-100 p-4 flex items-center justify-between flex-wrap gap-3">
      <button @click="router.back()"
        class="text-sm text-gray-500 hover:text-purple-600 flex items-center gap-1 transition">
        ← 返回
      </button>
      <div class="flex items-center gap-2">
        <button v-if="!isNew && todo" @click="handleToggleComplete" :class="[
          'px-4 py-2 rounded-xl text-sm font-medium transition',
          todo.Completed
            ? 'bg-gray-100 text-gray-600 hover:bg-gray-200'
            : 'bg-green-500 text-white hover:bg-green-600 shadow-md',
        ]">
          {{ todo.Completed ? '↩️ 取消完成' : '✓ 标记完成' }}
        </button>
        <button v-if="!isNew && todo && auth.hasPermission('todo:delete')" @click="handleDelete"
          class="px-4 py-2 rounded-xl text-sm font-medium text-red-600 bg-red-50 hover:bg-red-100 transition">
          🗑️ 删除
        </button>
        <button @click="handleSave" :disabled="saving"
          class="px-5 py-2 rounded-xl text-sm font-medium bg-purple-600 text-white hover:bg-purple-700 shadow-md disabled:opacity-50">
          {{ saving ? '保存中...' : '💾 保存' }}
        </button>
        <button v-if="!isNew && todo && !todo.Abandoned && !todo.Completed" @click="handleAbandon"
          class="px-4 py-2 rounded-xl text-sm font-medium text-orange-600 bg-orange-50 hover:bg-orange-100 transition">
          🚫 放弃
        </button>
        <button v-if="!isNew && todo && todo.Abandoned" @click="handleUnabandon"
          class="px-4 py-2 rounded-xl text-sm font-medium text-blue-600 bg-blue-50 hover:bg-blue-100 transition">
          ↩️ 恢复
        </button>
      </div>
    </div>

    <!-- 加载中 -->
    <div v-if="loading" class="bg-white rounded-2xl shadow-sm border border-gray-100 p-6">
      <div class="animate-pulse space-y-3">
        <div class="h-6 bg-gray-200 rounded w-1/2"></div>
        <div class="h-3 bg-gray-100 rounded w-full"></div>
        <div class="h-3 bg-gray-100 rounded w-2/3"></div>
      </div>
    </div>

    <!-- 表单 -->
    <div v-else class="bg-white rounded-2xl shadow-sm border border-gray-100 p-6 space-y-5">
      <!-- 完成态提示 -->
      <div v-if="!isNew && todo?.Completed"
        class="p-3 bg-green-50 border border-green-100 rounded-xl text-sm text-green-700 flex items-center gap-2">
        <span>✅</span>
        <span>此待办已完成</span>
        <span v-if="todo.CompletedAt" class="text-xs text-green-600 ml-auto">
          {{ formatDateTime(todo.CompletedAt) }}
        </span>
      </div>
      <!-- 放弃态提示 -->
      <div v-if="!isNew && todo?.Abandoned"
        class="p-3 bg-gray-100 border border-gray-200 rounded-xl text-sm text-gray-600 flex items-center gap-2">
        <span>🚫</span>
        <span>此待办已放弃</span>
        <span v-if="todo.AbandonedAt" class="text-xs text-gray-500 ml-auto">
          {{ formatDateTime(todo.AbandonedAt) }}
        </span>
      </div>

      <!-- 标题 -->
      <div>
        <label class="block text-sm font-medium text-gray-700 mb-1">
          标题 <span class="text-red-500">*</span>
        </label>
        <input v-model="form.Title" type="text" placeholder="要做什么？"
          class="w-full rounded-xl border-gray-200 focus:border-purple-400 focus:ring-2 focus:ring-purple-200 p-3 text-base font-medium" />
      </div>

      <!-- 描述 -->
      <div>
        <label class="block text-sm font-medium text-gray-700 mb-1">描述</label>
        <textarea v-model="form.Description" rows="4" placeholder="补充说明（可选）"
          class="w-full rounded-xl border-gray-200 focus:border-purple-400 focus:ring-2 focus:ring-purple-200 p-3 text-sm"></textarea>
      </div>

      <!-- 优先级 -->
      <div>
        <label class="block text-sm font-medium text-gray-700 mb-2">优先级</label>
        <div class="grid grid-cols-2 sm:grid-cols-4 gap-2">
          <button v-for="p in PRIORITIES" :key="p.value" type="button" @click="form.Priority = p.value" :class="[
            'flex items-center gap-2 p-3 rounded-xl border-2 transition text-left',
            form.Priority === p.value
              ? [p.borderClass, p.bgClass]
              : 'border-gray-100 bg-white hover:border-gray-200',
          ]">
            <span class="w-3 h-3 rounded-full flex-shrink-0" :style="{ backgroundColor: p.color }"></span>
            <span :class="['text-xs font-medium', form.Priority === p.value ? p.textClass : 'text-gray-700']">
              {{ p.name }}
            </span>
          </button>
        </div>
      </div>

      <!-- 分类 + 标签 -->
      <div class="grid grid-cols-1 sm:grid-cols-2 gap-4">
        <div>
          <label class="block text-sm font-medium text-gray-700 mb-1">分类</label>
          <select v-model.number="form.CategoryID"
            class="w-full rounded-xl border-gray-200 focus:border-purple-400 focus:ring-2 focus:ring-purple-200 p-2.5 text-sm">
            <option :value="0">无分类</option>
            <option v-for="c in store.categories" :key="c.ID" :value="c.ID">
              {{ c.Icon }} {{ c.Name }}
            </option>
          </select>
        </div>
        <div>
          <label class="block text-sm font-medium text-gray-700 mb-1">截止日期</label>
          <DatePicker v-model="form.DueDate" />
        </div>
      </div>

      <!-- 标签 -->
      <div>
        <label class="block text-sm font-medium text-gray-700 mb-1">
          标签 <span class="text-xs font-normal text-gray-400">（点击选择）</span>
        </label>
        <div v-if="store.tags.length === 0" class="text-xs text-gray-400 py-1">
          暂无标签，可在「标签管理」中创建
        </div>
        <div v-else class="flex flex-wrap gap-1.5">
          <button v-for="tag in store.tags" :key="tag.ID" type="button" @click="toggleTag(tag.ID)" :class="[
            'text-xs px-2.5 py-1 rounded-full border transition',
            form.TagIDs.includes(tag.ID)
              ? 'border-transparent text-white'
              : 'border-gray-200 text-gray-600 hover:border-gray-300',
          ]" :style="form.TagIDs.includes(tag.ID) ? { backgroundColor: tag.Color || '#636e72' } : {}">
            #{{ tag.Name }}
          </button>
        </div>
      </div>

      <!-- 分配给（孩子角色隐藏） -->
      <div v-if="auth.user?.Role !== 'child'">
        <label class="block text-sm font-medium text-gray-700 mb-1">分配给</label>
        <select v-model.number="form.AssigneeID"
          class="w-full rounded-xl border-gray-200 focus:border-purple-400 focus:ring-2 focus:ring-purple-200 p-2.5 text-sm">
          <option v-for="u in assignableUsers" :key="u.ID" :value="u.ID">
            {{ u.DisplayName }} {{ u.ID === currentUserId ? '（我自己）' : '' }}
          </option>
        </select>
      </div>

      <!-- 重复设置 -->
      <div>
        <RepeatPicker v-model="repeatForm" :disabled="!canEditRepeat" />
        <div v-if="!canEditRepeat" class="text-xs text-gray-400 mt-1">
          💡 只有重复任务的最后一条可以修改规则
        </div>
      </div>

      <!-- 附件 -->
      <AttachmentPanel v-if="!isNew && todo" :todo-id="todo.ID" :readonly="!auth.hasPermission('todo:write')" />
      <div v-else class="text-xs text-gray-400 p-3 bg-gray-50 rounded-lg">
        💡 附件功能在保存后可上传
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, watch, onMounted } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useAuthStore } from '@/stores/auth'
import { useTodoStore } from '@/stores/todo'
import { listUsers, type User } from '@/api/auth'
import {
  getTodo,
  createTodo,
  updateTodo,
  deleteTodo,
  completeTodo,
  uncompleteTodo,
  createTemplate,
  abandonTodo,
  unabandonTodo,
  type Todo,
} from '@/api/todo'
import { toast } from '@/composables/useToast'
import { PRIORITIES } from '@/utils/priority'
import { emptyRepeatForm, validateRepeatForm, type RepeatForm } from '@/utils/repeat'
import RepeatPicker from '@/components/RepeatPicker.vue'
import DatePicker from '@/components/DatePicker.vue'
import AttachmentPanel from '@/components/AttachmentPanel.vue'

const route = useRoute()
const router = useRouter()
const auth = useAuthStore()
const store = useTodoStore()

const isNew = computed(() => route.path === '/todos/new')
const loading = ref(false)
const saving = ref(false)
const todo = ref<Todo | null>(null)
const familyUsers = ref<User[]>([])

const currentUserId = computed(() => auth.user?.ID || 0)

const assignableUsers = computed(() => {
  if (auth.user?.Role === 'child') {
    return familyUsers.value.filter(u => u.ID === currentUserId.value)
  }
  return familyUsers.value
})

const form = ref({
  Title: '',
  Description: '',
  Priority: 1,
  CategoryID: 0,
  TagIDs: [] as number[],
  DueDate: '',
  AssigneeID: currentUserId.value,
})

function initFormFromTodo(t: Todo | null) {
  if (t) {
    form.value = {
      Title: t.Title,
      Description: t.Description || '',
      Priority: t.Priority,
      CategoryID: t.CategoryID || 0,
      TagIDs: (t.Tags || []).map(tag => tag.ID),
      DueDate: t.DueDate ? t.DueDate.slice(0, 10) : '',
      AssigneeID: t.AssigneeID,
    }
  } else {
    form.value = {
      Title: '',
      Description: '',
      Priority: 2,
      CategoryID: 0,
      TagIDs: [],
      DueDate: '',
      AssigneeID: currentUserId.value,
    }
  }
}

const canEditRepeat = computed(() => {
  // 新建时总能编辑
  if (isNew.value) return true
  // 编辑时，只有未完成的重复任务实例才能改
  if (todo.value && todo.value.TemplateID > 0 && !todo.value.Completed) return true
  return false
})

async function loadTodo() {
  if (isNew.value) {
    todo.value = null
    initFormFromTodo(null)
    repeatForm.value = emptyRepeatForm()
    return
  }
  const id = Number(route.params.id)
  if (!id) {
    router.replace('/todos')
    return
  }
  loading.value = true
  try {
    const t = await getTodo(id)
    todo.value = t
    initFormFromTodo(t)
    // 同步重复规则到 repeatForm
    if (t.Template) {
      repeatForm.value = {
        RepeatType: t.Template.RepeatType,
        RepeatInterval: t.Template.RepeatInterval,
        RepeatDaysOfWeek: t.Template.RepeatDaysOfWeek || '',
        RepeatDaysOfMonth: t.Template.RepeatDaysOfMonth || '',
      }
    } else {
      repeatForm.value = emptyRepeatForm()
    }
  } catch (error: any) {
    toast.error('加载失败：' + (error.message || '未知错误'))
    router.replace('/todos')
  } finally {
    loading.value = false
  }
}

function toggleTag(id: number) {
  const idx = form.value.TagIDs.indexOf(id)
  if (idx >= 0) form.value.TagIDs.splice(idx, 1)
  else form.value.TagIDs.push(id)
}

// 分离出 repeatForm，方便和 RepeatPicker 双向绑定
const repeatForm = ref<RepeatForm>(emptyRepeatForm())

// 在 handleSave 中组装数据
async function handleSave() {
  if (!form.value.Title.trim()) {
    toast.warning('请输入标题')
    return
  }

  const baseData: any = {
    Title: form.value.Title.trim(),
    Description: form.value.Description.trim(),
    Priority: form.value.Priority,
    CategoryID: form.value.CategoryID,
    TagIDs: form.value.TagIDs,
    DueDate: form.value.DueDate ? new Date(form.value.DueDate + 'T12:00:00').toISOString() : null,
    AssigneeID: form.value.AssigneeID,
  }

  // 如果允许编辑重复规则，一并提交
  if (canEditRepeat.value && repeatForm.value.RepeatType !== 'none') {
    const err = validateRepeatForm(repeatForm.value)
    if (err) {
      toast.warning(err)
      return
    }
    baseData.RepeatType = repeatForm.value.RepeatType
    baseData.RepeatInterval = repeatForm.value.RepeatInterval
    baseData.RepeatDaysOfWeek = repeatForm.value.RepeatDaysOfWeek
    baseData.RepeatDaysOfMonth = repeatForm.value.RepeatDaysOfMonth
  }

  saving.value = true
  try {
    if (isNew.value) {
      if (repeatForm.value.RepeatType !== 'none') {
        await createTemplate({
          ...baseData,
          StartDate: baseData.DueDate,
        })
        toast.success('重复任务已创建')
      } else {
        await createTodo(baseData)
        toast.success('已创建')
      }
      router.push('/todos')
    } else if (todo.value) {
      await updateTodo(todo.value.ID, baseData)
      toast.success('已保存')
      const t = await getTodo(todo.value.ID)
      todo.value = t
      initFormFromTodo(t)
    }
  } catch (error: any) {
    toast.error('保存失败：' + (error.message || '未知错误'))
  } finally {
    saving.value = false
  }
}

async function handleToggleComplete() {
  if (!todo.value) return
  try {
    if (todo.value.Completed) {
      await uncompleteTodo(todo.value.ID)
      toast.success('已取消完成')
    } else {
      await completeTodo(todo.value.ID)
      toast.success('已完成')
    }
    const t = await getTodo(todo.value.ID)
    todo.value = t
  } catch (error: any) {
    toast.error('操作失败：' + (error.message || '未知错误'))
  }
}

async function handleDelete() {
  if (!todo.value) return

  // 根据是否是重复任务显示不同的确认文案
  let msg = `确定删除「${todo.value.Title}」吗？`
  if (todo.value.TemplateID > 0 && !todo.value.Completed) {
    msg = `这是重复任务的最后一次。\n删除后将不再自动生成新的任务。\n\n确定删除「${todo.value.Title}」吗？`
  }

  if (!confirm(msg)) return
  try {
    await deleteTodo(todo.value.ID)
    toast.success('已删除')
    router.push('/todos')
  } catch (error: any) {
    toast.error('删除失败：' + (error.message || '未知错误'))
  }
}

async function handleAbandon() {
  if (!todo.value) return
  if (!confirm('确定放弃此待办吗？放弃后仍可在列表底部恢复。')) return
  try {
    await abandonTodo(todo.value.ID)
    toast.success('已放弃')
    const t = await getTodo(todo.value.ID)
    todo.value = t
  } catch (error: any) {
    toast.error('操作失败：' + (error.message || '未知错误'))
  }
}

async function handleUnabandon() {
  if (!todo.value) return
  try {
    await unabandonTodo(todo.value.ID)
    toast.success('已恢复')
    const t = await getTodo(todo.value.ID)
    todo.value = t
  } catch (error: any) {
    toast.error('操作失败：' + (error.message || '未知错误'))
  }
}

function formatDateTime(s: string) {
  const d = new Date(s)
  return d.toLocaleString('zh-CN', { month: 'numeric', day: 'numeric', hour: '2-digit', minute: '2-digit' })
}

watch(() => route.path, loadTodo)

onMounted(async () => {
  await Promise.all([
    store.loadCategories(),
    store.loadTags(),
    listUsers().then(u => { familyUsers.value = u }).catch(() => { }),
    loadTodo(),
  ])
})
</script>