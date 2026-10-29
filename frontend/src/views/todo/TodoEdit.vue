<template>
  <div class="w-full max-w-3xl mx-auto space-y-4">
    <!-- 面包屑 -->
    <div class="flex items-center gap-2 text-sm text-gray-500">
      <router-link to="/" class="hover:text-purple-600"> 🏠 首页 </router-link>
      <span>/</span>
      <router-link to="/todos" class="hover:text-purple-600"> 📝 待办事项 </router-link>
      <span>/</span>
      <span class="text-gray-700 font-medium">{{ isNew ? '新建' : '编辑' }}</span>
    </div>

    <!-- 加载中 -->
    <div v-if="loading" class="bg-white rounded-2xl shadow-sm border border-gray-100 p-6">
      <div class="animate-pulse space-y-3">
        <div class="h-6 bg-gray-200 rounded w-1/2" />
        <div class="h-3 bg-gray-100 rounded w-full" />
      </div>
    </div>

    <!-- 表单 -->
    <div v-else class="bg-white rounded-2xl shadow-sm border border-gray-100 p-6 space-y-5">
      <!-- 标题 -->
      <div>
        <label class="block text-sm font-medium text-gray-700 mb-1">
          标题 <span class="text-red-500">*</span>
        </label>
        <input
          v-model="form.Title"
          type="text"
          placeholder="要做什么？"
          class="w-full rounded-xl border-gray-200 focus:border-purple-400 focus:ring-2 focus:ring-purple-200 p-3 text-base"
        />
      </div>

      <!-- 描述 -->
      <div>
        <label class="block text-sm font-medium text-gray-700 mb-1">描述</label>
        <textarea
          v-model="form.Description"
          rows="4"
          placeholder="补充说明（可选）"
          class="w-full rounded-xl border-gray-200 focus:border-purple-400 focus:ring-2 focus:ring-purple-200 p-3 text-base"
        />
      </div>

      <!-- ============ 子任务：有内容时才显示 label ============ -->
      <div class="flex items-start gap-4">
        <label
          v-if="normalItems.length > 0"
          class="w-20 text-right text-sm font-medium text-gray-700 flex-shrink-0 pt-2"
        >
          子任务
        </label>
        <div class="flex-1 space-y-2">
          <div v-if="normalItems.length > 0" class="space-y-1.5 mb-2">
            <div
              v-for="(item, idx) in normalItems"
              :key="idx"
              class="flex items-center gap-2 p-2 bg-gray-50 rounded-lg"
            >
              <input
                v-model="item.Title"
                type="text"
                class="flex-1 bg-transparent border-b border-gray-200 text-sm focus:outline-none focus:border-purple-400 p-1"
              />
              <button
                class="text-red-400 hover:text-red-600 text-sm px-2"
                @click="normalItems.splice(idx, 1)"
              >
                ✕
              </button>
            </div>
          </div>

          <div v-if="isAddingItem" class="flex items-center gap-2">
            <input
              v-model="newItemTitle"
              type="text"
              placeholder="输入子任务内容，回车确认"
              class="flex-1 rounded-xl border-gray-200 p-2.5 text-sm focus:border-purple-400 focus:ring-2 focus:ring-purple-200"
              @keyup.enter="addNormalItem"
            />
            <button
              type="button"
              class="px-4 py-2.5 rounded-xl bg-purple-600 text-white text-sm hover:bg-purple-700 transition"
              @click="addNormalItem"
            >
              添加
            </button>
            <button
              type="button"
              class="px-4 py-2.5 rounded-xl bg-gray-100 text-gray-700 text-sm hover:bg-gray-200 transition"
              @click="cancelAddItem"
            >
              取消
            </button>
          </div>
          <button
            v-else
            type="button"
            class="text-sm font-medium text-purple-600 hover:text-purple-700 flex items-center gap-1 py-1"
            @click="isAddingItem = true"
          >
            ➕ 新建子任务
          </button>
        </div>
      </div>

      <!-- ============ 优先级（自定义下拉）+ 分配给 ============ -->
      <div class="flex flex-col sm:flex-row gap-4">
        <!-- 优先级：自定义下拉，触发按钮跟随颜色，选项各自颜色 -->
        <div class="flex-1">
          <label class="block text-sm font-medium text-gray-700 mb-1">优先级</label>
          <div ref="priorityDropdownRef" class="relative">
            <!-- 触发按钮 -->
            <button
              type="button"
              :class="[
                'w-full rounded-xl border-2 pl-8 pr-8 p-2.5 text-sm text-left flex items-center transition',
                currentPriority.borderClass,
                currentPriority.textClass,
                currentPriority.bgClass,
              ]"
              @click="priorityOpen = !priorityOpen"
            >
              <span
                class="absolute left-3 top-1/2 -translate-y-1/2 w-3 h-3 rounded-full pointer-events-none"
                :style="{ backgroundColor: currentPriority.color }"
              />
              <span class="flex-1">{{ currentPriority.name }}</span>
              <svg
                :class="[
                  'absolute right-3 top-1/2 -translate-y-1/2 w-4 h-4 pointer-events-none transition-transform',
                  priorityOpen ? 'rotate-180' : '',
                ]"
                fill="none"
                stroke="currentColor"
                viewBox="0 0 24 24"
              >
                <path
                  stroke-linecap="round"
                  stroke-linejoin="round"
                  stroke-width="2"
                  d="M19 9l-7 7-7-7"
                />
              </svg>
            </button>

            <!-- 下拉列表：每个选项有自己的颜色 -->
            <Transition
              enter-active-class="transition ease-out duration-100"
              enter-from-class="opacity-0 -translate-y-1"
              enter-to-class="opacity-100 translate-y-0"
              leave-active-class="transition ease-in duration-75"
              leave-from-class="opacity-100 translate-y-0"
              leave-to-class="opacity-0 -translate-y-1"
            >
              <div
                v-if="priorityOpen"
                class="absolute z-20 mt-1 w-full bg-white rounded-xl shadow-lg border border-gray-200 py-1 overflow-hidden"
              >
                <button
                  v-for="p in PRIORITIES"
                  :key="p.value"
                  type="button"
                  :class="[
                    'w-full px-3 py-2 text-sm text-left flex items-center gap-2 hover:bg-gray-50 transition',
                    form.Priority === p.value ? 'bg-gray-50 font-medium' : '',
                  ]"
                  @click="selectPriority(p.value)"
                >
                  <span
                    class="w-3 h-3 rounded-full flex-shrink-0"
                    :style="{ backgroundColor: p.color }"
                  />
                  <span :class="p.textClass">{{ p.name }}</span>
                  <svg
                    v-if="form.Priority === p.value"
                    class="ml-auto w-4 h-4 text-purple-600"
                    fill="none"
                    stroke="currentColor"
                    viewBox="0 0 24 24"
                  >
                    <path
                      stroke-linecap="round"
                      stroke-linejoin="round"
                      stroke-width="2"
                      d="M5 13l4 4L19 7"
                    />
                  </svg>
                </button>
              </div>
            </Transition>
          </div>
        </div>

        <!-- 分配给 -->
        <div v-if="auth.user?.Role !== 'child'" class="flex-1">
          <label class="block text-sm font-medium text-gray-700 mb-1">分配给</label>
          <select
            v-model.number="form.AssigneeID"
            class="w-full rounded-xl border-gray-200 focus:border-purple-400 focus:ring-2 focus:ring-purple-200 p-2.5 text-sm"
          >
            <option v-for="u in assignableUsers" :key="u.ID" :value="u.ID">
              {{ u.DisplayName }} {{ u.ID === currentUserId ? '（我自己）' : '' }}
            </option>
          </select>
        </div>
      </div>

      <!-- 分类 + 截止日期 -->
      <div class="grid grid-cols-1 sm:grid-cols-2 gap-4">
        <div>
          <label class="block text-sm font-medium text-gray-700 mb-1">分类</label>
          <select
            v-model.number="form.CategoryID"
            class="w-full rounded-xl border-gray-200 focus:border-purple-400 focus:ring-2 focus:ring-purple-200 p-2.5 text-sm"
          >
            <option :value="0">无分类</option>
            <option v-for="c in sortedCategories" :key="c.ID" :value="c.ID">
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
          <button
            v-for="tag in store.tags"
            :key="tag.ID"
            type="button"
            :class="[
              'text-xs px-2.5 py-1 rounded-full border transition',
              form.TagIDs.includes(tag.ID)
                ? 'border-transparent text-white'
                : 'border-gray-200 text-gray-600 hover:border-gray-300',
            ]"
            :style="form.TagIDs.includes(tag.ID) ? { backgroundColor: tag.Color || '#636e72' } : {}"
            @click="toggleTag(tag.ID)"
          >
            #{{ tag.Name }}
          </button>
        </div>
      </div>

      <!-- ============ 高级设置（折叠低频选项） ============ -->
      <div class="border-t border-gray-100 pt-4">
        <button
          type="button"
          class="w-full flex items-center gap-2 text-sm font-medium text-gray-600 hover:text-purple-600 transition text-left"
          @click="showAdvanced = !showAdvanced"
        >
          <svg
            :class="['w-4 h-4 transition-transform', showAdvanced ? 'rotate-90' : '']"
            fill="none"
            stroke="currentColor"
            viewBox="0 0 24 24"
          >
            <path
              stroke-linecap="round"
              stroke-linejoin="round"
              stroke-width="2"
              d="M9 5l7 7-7 7"
            />
          </svg>
          <span>⚙️ 高级设置</span>
          <span class="text-xs font-normal text-gray-400"> （重复任务、完成积分、课程联动） </span>
          <!-- 已启用时的徽标提示 -->
          <span
            v-if="advancedActive"
            class="ml-auto text-xs px-2 py-0.5 rounded-full bg-purple-100 text-purple-700 font-medium"
          >
            已启用
          </span>
        </button>

        <div v-show="showAdvanced" class="mt-4 pl-4 border-l-2 border-gray-100 space-y-5">
          <!-- 重复 -->
          <div v-if="canEditRepeat">
            <RepeatPicker v-model="repeatForm" />
          </div>
          <div
            v-else-if="todo?.Template"
            class="p-3 bg-purple-50 rounded-xl border border-purple-100 text-xs text-purple-700"
          >
            🔁 当前重复规则：{{ repeatLabel }}
            <div class="mt-1 text-purple-500">只有重复任务的最后一次可以修改规则</div>
          </div>

          <!-- 完成积分 -->
          <div v-if="auth.user?.Role === 'admin'">
            <label class="block text-sm font-medium text-gray-700 mb-1">
              完成积分
              <span class="text-xs font-normal text-gray-400">（完成此待办获得的积分）</span>
            </label>
            <input
              v-model.number="form.PointsPerCompletion"
              type="number"
              min="0"
              class="w-full rounded-xl border-gray-200 focus:border-purple-400 focus:ring-2 focus:ring-purple-200 p-2.5 text-sm"
            />
          </div>
          <div v-else class="text-xs text-gray-400 p-2 bg-gray-50 rounded-lg">
            💡 完成此待办可获得 {{ form.PointsPerCompletion }} 积分
          </div>

          <!-- 课程待办 -->
          <div>
            <label class="flex items-center gap-2 cursor-pointer">
              <input v-model="form.IsCourseTask" type="checkbox" class="rounded" />
              <span class="text-sm font-medium text-gray-700">🎓 这是课程待办</span>
            </label>
            <p class="text-xs text-gray-400 mt-1 ml-6">完成后会生成待确认的课时消耗记录</p>

            <div v-if="form.IsCourseTask" class="mt-3 ml-6 space-y-3">
              <div>
                <label class="block text-sm font-medium text-gray-700 mb-1">关联课程</label>
                <select
                  v-model.number="form.LinkedCourseID"
                  :disabled="!form.AssigneeID || courses.length === 0"
                  class="w-full rounded-xl border-gray-200 p-2.5 text-sm disabled:bg-gray-50 disabled:cursor-not-allowed"
                >
                  <option :value="0">
                    {{
                      !form.AssigneeID
                        ? '请先选择"分配给"'
                        : courses.length === 0
                          ? '该孩子暂无课程'
                          : '请选择'
                    }}
                  </option>
                  <option v-for="c in courses" :key="c.ID" :value="c.ID">
                    {{ c.CourseName }}（剩余 {{ c.RemainingHours }} 课时）
                  </option>
                </select>
                <p v-if="!form.AssigneeID" class="text-xs text-gray-400 mt-1">
                  请先在上方选择"分配给"哪个孩子
                </p>
                <p v-else-if="courses.length === 0" class="text-xs text-gray-400 mt-1">
                  该孩子还没有任何课程，请先到课时管理中添加
                </p>
              </div>
              <div>
                <label class="block text-sm font-medium text-gray-700 mb-1">默认备注</label>
                <input
                  v-model="form.DefaultNote"
                  type="text"
                  placeholder="如：画画课"
                  class="w-full rounded-xl border-gray-200 p-2.5 text-sm"
                />
              </div>
            </div>
          </div>
        </div>
      </div>

      <!-- 附件（保持在原位，编辑时才显示上传区） -->
      <AttachmentPanel
        v-if="!isNew && todo"
        :todo-id="todo.ID"
        :readonly="!auth.hasPermission('todo:upload')"
      />
      <div v-else class="text-xs text-gray-400 p-3 bg-gray-50 rounded-lg">
        💡 附件功能在保存后可上传
      </div>

      <!-- 保存/取消 -->
      <div class="pt-4 border-t border-gray-100 flex items-center justify-end gap-2">
        <button
          class="px-4 py-2 rounded-xl text-sm font-medium text-gray-600 bg-gray-100 hover:bg-gray-200 transition"
          @click="handleCancel"
        >
          取消
        </button>
        <button
          :disabled="saving"
          class="px-6 py-2 rounded-xl text-sm font-medium bg-purple-600 text-white hover:bg-purple-700 shadow-md disabled:opacity-50"
          @click="handleSave"
        >
          {{ saving ? '保存中...' : '💾 保存' }}
        </button>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, watch, onMounted, onBeforeUnmount } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useAuthStore } from '@/stores/auth'
import { useTodoStore } from '@/stores/todo'
import { useRewardStore } from '@/stores/reward'
import { listUsers, type User } from '@/api/auth'
import {
  getTodo,
  createTodo,
  updateTodo,
  createTemplate,
  type Todo,
  type TodoItemPayload,
} from '@/api/todo'
import { getCoursesByChild, type Course } from '@/api/course'
import { toast } from '@/composables/useToast'
import { PRIORITIES, getPriorityInfo } from '@/utils/priority'
import {
  emptyRepeatForm,
  validateRepeatForm,
  getRepeatLabel,
  type RepeatForm,
} from '@/utils/repeat'
import DatePicker from '@/components/ui/DatePicker.vue'
import RepeatPicker from '@/views/todo/components/RepeatPicker.vue'
import AttachmentPanel from '@/views/todo/components/AttachmentPanel.vue'

const route = useRoute()
const router = useRouter()
const auth = useAuthStore()
const store = useTodoStore()
const rewardStore = useRewardStore()

const courses = ref<Course[]>([])
const isNew = computed(() => route.path === '/todos/new')
const loading = ref(false)
const saving = ref(false)
const todo = ref<Todo | null>(null)
const familyUsers = ref<User[]>([])

const currentUserId = computed(() => auth.user?.ID || 0)

// 优先级下拉
const priorityOpen = ref(false)
const priorityDropdownRef = ref<HTMLElement | null>(null)
const currentPriority = computed(() => getPriorityInfo(form.value.Priority))

function selectPriority(v: number) {
  form.value.Priority = v
  priorityOpen.value = false
}

function handleClickOutside(e: MouseEvent) {
  if (priorityDropdownRef.value && !priorityDropdownRef.value.contains(e.target as Node)) {
    priorityOpen.value = false
  }
}

// 高级设置折叠
const showAdvanced = ref(false)

// 高级设置区是否有任何非默认配置（用于显示"已启用"徽标）
const advancedActive = computed(() => {
  return (
    repeatForm.value.RepeatType !== 'none' ||
    form.value.IsCourseTask ||
    form.value.LinkedCourseID > 0
  )
})

const assignableUsers = computed(() => {
  if (auth.user?.Role === 'child') {
    return familyUsers.value.filter((u) => u.ID === currentUserId.value)
  }
  return familyUsers.value
})

const sortedCategories = computed(() =>
  [...store.categories].sort((a, b) => {
    const sa = a.SortOrder ?? 0
    const sb = b.SortOrder ?? 0
    if (sa !== sb) return sa - sb
    return a.ID - b.ID
  }),
)

const canEditRepeat = computed(() => {
  if (isNew.value) return true
  if (todo.value && todo.value.TemplateID > 0 && !todo.value.Completed && !todo.value.Abandoned)
    return true
  return false
})

const repeatLabel = computed(() => {
  if (!todo.value?.Template) return ''
  return getRepeatLabel(todo.value.Template)
})

const form = ref({
  Title: '',
  Description: '',
  Priority: 0,
  CategoryID: 0,
  TagIDs: [] as number[],
  DueDate: '',
  AssigneeID: 0,
  PointsPerCompletion: 1,
  IsCourseTask: false,
  LinkedCourseID: 0,
  DefaultNote: '',
})

const repeatForm = ref<RepeatForm>(emptyRepeatForm())

// 子任务相关
const normalItems = ref<TodoItemPayload[]>([])
const isAddingItem = ref(false)
const newItemTitle = ref('')

function addNormalItem() {
  const title = newItemTitle.value.trim()
  if (!title) return
  normalItems.value.push({ Title: title })
  newItemTitle.value = ''
  isAddingItem.value = false
}

function cancelAddItem() {
  newItemTitle.value = ''
  isAddingItem.value = false
}

function toggleTag(id: number) {
  const idx = form.value.TagIDs.indexOf(id)
  if (idx >= 0) form.value.TagIDs.splice(idx, 1)
  else form.value.TagIDs.push(id)
}

async function loadCoursesForAssignee() {
  if (!form.value.AssigneeID) {
    courses.value = []
    return
  }
  try {
    courses.value = await getCoursesByChild(form.value.AssigneeID)
  } catch (e) {
    console.error('加载课程失败', e)
    courses.value = []
  }
}

watch(
  () => form.value.AssigneeID,
  async (_newId, _oldId) => {
    await loadCoursesForAssignee()
    if (
      form.value.LinkedCourseID > 0 &&
      !courses.value.find((c) => c.ID === form.value.LinkedCourseID)
    ) {
      form.value.LinkedCourseID = 0
    }
  },
)

function initFormFromTodo(t: Todo | null) {
  if (t) {
    form.value = {
      Title: t.Title,
      Description: t.Description || '',
      Priority: t.Priority ?? 0,
      CategoryID: t.CategoryID || 0, // 编辑模式保留原值
      TagIDs: (t.Tags || []).map((tag) => tag.ID),
      DueDate: t.DueDate ? t.DueDate.slice(0, 10) : '',
      AssigneeID: t.AssigneeID,
      PointsPerCompletion: t.PointsPerCompletion ?? 1,
      IsCourseTask: t.IsCourseTask ?? false,
      LinkedCourseID: t.LinkedCourseID ?? 0,
      DefaultNote: t.DefaultNote || '',
    }
    if (t.Items && t.Items.length > 0) {
      normalItems.value = t.Items.map((item) => ({ Title: item.Title }))
    }
  } else {
    form.value = {
      Title: '',
      Description: '',
      Priority: 0,
      // ⬇️ 默认选中第一个分类（如无分类则回落到 0 表示"无分类"）
      CategoryID: sortedCategories.value[0]?.ID ?? 0,
      TagIDs: [],
      DueDate: '',
      AssigneeID: currentUserId.value,
      PointsPerCompletion: rewardStore.defaultPoints,
      IsCourseTask: false,
      LinkedCourseID: 0,
      DefaultNote: '',
    }
    normalItems.value = []
  }
}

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

function handleCancel() {
  if (isNew.value) router.push('/todos')
  else if (todo.value) router.push(`/todos/${todo.value.ID}`)
}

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
    PointsPerCompletion: form.value.PointsPerCompletion,
    IsCourseTask: form.value.IsCourseTask,
    LinkedCourseID: form.value.IsCourseTask ? form.value.LinkedCourseID : 0,
    DefaultNote: form.value.IsCourseTask ? form.value.DefaultNote : '',
    TodoType: 'normal',
    Items: normalItems.value,
  }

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
        const err = validateRepeatForm(repeatForm.value)
        if (err) {
          toast.warning(err)
          saving.value = false
          return
        }
        await createTemplate({
          ...baseData,
          RepeatType: repeatForm.value.RepeatType,
          RepeatInterval: repeatForm.value.RepeatInterval,
          RepeatDaysOfWeek: repeatForm.value.RepeatDaysOfWeek,
          RepeatDaysOfMonth: repeatForm.value.RepeatDaysOfMonth,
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
      router.push(`/todos/${todo.value.ID}`)
    }
  } catch (error: any) {
    toast.error('保存失败：' + (error.message || '未知错误'))
  } finally {
    saving.value = false
  }
}

watch(() => route.path, loadTodo)

onMounted(async () => {
  // 先加载分类/标签/用户（新建待办默认分类、可选承担人都依赖它们）
  await Promise.all([
    store.loadCategories(),
    store.loadTags(),
    listUsers()
      .then((u) => {
        familyUsers.value = u
      })
      .catch(() => {}),
  ])

  // 依赖加载完再初始化 todo（保证新建时默认分类能被正确取到）
  await loadTodo()

  await rewardStore.loadSettings()
  await loadCoursesForAssignee()

  // 编辑模式默认展开高级设置
  showAdvanced.value = !isNew.value

  document.addEventListener('click', handleClickOutside)
})

onBeforeUnmount(() => {
  document.removeEventListener('click', handleClickOutside)
})
</script>
