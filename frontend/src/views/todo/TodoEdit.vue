<template>
  <div class="w-full max-w-3xl mx-auto space-y-4 pb-12">
    <!-- 面包屑 -->
    <div class="flex items-center gap-2 text-sm text-gray-500">
      <router-link to="/" class="hover:text-purple-600 transition">🏠 首页</router-link>
      <span>/</span>
      <router-link to="/todos" class="hover:text-purple-600 transition">📝 待办事项</router-link>
      <span>/</span>
      <span class="text-gray-800 font-medium">{{ isNew ? '新建待办' : '编辑待办' }}</span>
    </div>

    <!-- 加载中 -->
    <div v-if="loading" class="bg-white rounded-2xl shadow-sm border border-gray-100 p-8">
      <div class="animate-pulse space-y-4">
        <div class="h-8 bg-gray-100 rounded-lg w-1/3" />
        <div class="h-24 bg-gray-50 rounded-xl w-full" />
      </div>
    </div>

    <!-- 主体表单 -->
    <div v-else class="space-y-4">
      <!-- 卡片 1：核心信息 -->
      <div class="bg-white rounded-2xl shadow-sm border border-gray-100 p-6 sm:p-8 space-y-5">
        <!-- 标题 -->
        <div>
          <label class="block text-sm font-medium text-gray-700 mb-2"
            >标题 <span class="text-red-500">*</span></label
          >
          <input
            v-model="form.Title"
            type="text"
            placeholder="准备做点什么？"
            class="w-full text-xl sm:text-2xl font-bold text-gray-800 placeholder-gray-300 rounded-xl border border-transparent bg-gray-50/50 hover:bg-gray-50 focus:bg-white focus:border-purple-400 focus:ring-4 focus:ring-purple-100 px-4 py-3 transition-all"
            autofocus
          />
          <p v-if="!isNew" class="text-xs text-gray-400 mt-2">修改标题后，点击下方的保存按钮生效</p>
        </div>

        <!-- 描述 -->
        <div>
          <label class="block text-sm font-medium text-gray-700 mb-2">描述</label>
          <textarea
            v-model="form.Description"
            rows="3"
            placeholder="补充说明（可选）..."
            class="w-full rounded-xl border border-gray-200 focus:border-purple-400 focus:ring-2 focus:ring-purple-100 p-3.5 text-sm text-gray-700 placeholder-gray-400 transition-all resize-none"
          />
        </div>

        <!-- 子任务区 -->
        <div v-if="form.TodoType === 'normal'" class="flex items-start gap-4">
          <div class="flex-1 space-y-3">
            <div v-if="normalItems.length > 0" class="space-y-2">
              <div
                v-for="(item, idx) in normalItems"
                :key="idx"
                class="group flex items-center gap-3 p-2.5 bg-gray-50 hover:bg-gray-100/80 rounded-xl transition-colors border border-transparent hover:border-gray-200"
              >
                <div
                  class="w-1.5 h-1.5 rounded-full bg-gray-300 group-hover:bg-purple-400 transition-colors flex-shrink-0"
                />
                <input
                  v-model="item.Title"
                  type="text"
                  class="flex-1 bg-transparent text-sm text-gray-700 focus:outline-none"
                />
                <button
                  class="text-gray-400 hover:text-red-500 opacity-0 group-hover:opacity-100 transition-all text-sm px-1"
                  title="删除子任务"
                  @click="normalItems.splice(idx, 1)"
                >
                  ✕
                </button>
              </div>
            </div>

            <div
              v-if="isAddingItem"
              class="flex items-center gap-2 bg-purple-50/50 p-2 rounded-xl border border-purple-100"
            >
              <input
                v-model="newItemTitle"
                type="text"
                placeholder="输入子任务内容，回车确认"
                class="flex-1 rounded-lg border-gray-200 p-2 text-sm focus:border-purple-400 focus:ring-1 focus:ring-purple-200 bg-white"
                @keyup.enter="addNormalItem"
              />
              <button
                type="button"
                class="px-3 py-2 rounded-lg bg-purple-600 text-white text-sm hover:bg-purple-700 transition shadow-sm"
                @click="addNormalItem"
              >
                添加
              </button>
              <button
                type="button"
                class="px-3 py-2 rounded-lg bg-white text-gray-600 text-sm border border-gray-200 hover:bg-gray-50 transition"
                @click="cancelAddItem"
              >
                取消
              </button>
            </div>
            <button
              v-else
              type="button"
              class="text-sm font-medium text-purple-600 hover:text-purple-800 flex items-center gap-1.5 py-1 px-2 -ml-2 rounded-lg hover:bg-purple-50 transition-colors"
              @click="isAddingItem = true"
            >
              <svg class="w-4 h-4" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                <path
                  stroke-linecap="round"
                  stroke-linejoin="round"
                  stroke-width="2"
                  d="M12 4v16m8-8H4"
                />
              </svg>
              添加子任务
            </button>
          </div>
        </div>

        <!-- ============ 锻炼待办：只读展示（编辑模式） ============ -->
        <div v-if="form.TodoType === 'workout'" class="flex items-start gap-4">
          <label class="w-20 text-right text-sm font-medium text-gray-700 flex-shrink-0 pt-2"
            >动作清单</label
          >
          <div class="flex-1 space-y-3">
            <div v-if="workoutItems.length > 0" class="space-y-2">
              <div
                v-for="(item, idx) in workoutItems"
                :key="item.ID || idx"
                :class="[
                  'flex items-center gap-2 p-2.5 rounded-lg border',
                  item.IsWarmup ? 'bg-orange-50 border-orange-100' : 'bg-gray-50 border-gray-100',
                ]"
              >
                <span
                  v-if="item.IsWarmup"
                  class="text-xs text-orange-500 bg-orange-100 px-1.5 py-0.5 rounded"
                  >热身</span
                >
                <span class="text-sm font-medium text-gray-700 w-24">{{ item.Exercise }}</span>
                <span class="text-xs text-gray-500">{{ item.Level }}级</span>

                <!-- 组数 -->
                <input
                  v-model.number="item.Sets"
                  type="number"
                  min="1"
                  class="w-14 rounded border-gray-200 p-1 text-center text-sm"
                />
                <span class="text-gray-400">×</span>
                <!-- 次数 -->
                <input
                  v-model.number="item.Reps"
                  type="number"
                  min="1"
                  class="w-14 rounded border-gray-200 p-1 text-center text-sm"
                />
                <span class="text-xs text-gray-500">{{
                  item.Unit === 'seconds' ? '秒' : '个'
                }}</span>

                <!-- ⬇️ 左右标识 -->
                <span
                  v-if="item.Modifier === 'left'"
                  class="text-xs text-orange-600 bg-orange-50 px-1.5 py-0.5 rounded border border-orange-200"
                  >左</span
                >
                <span
                  v-if="item.Modifier === 'right'"
                  class="text-xs text-orange-600 bg-orange-50 px-1.5 py-0.5 rounded border border-orange-200"
                  >右</span
                >
              </div>
            </div>
          </div>
        </div>
      </div>

      <!-- 卡片 2：分类与标签 -->
      <div class="bg-white rounded-2xl shadow-sm border border-gray-100 p-6 sm:p-8 space-y-5">
        <div class="grid grid-cols-1 sm:grid-cols-2 gap-5">
          <!-- 优先级 (自定义下拉) -->
          <div>
            <label class="block text-sm font-medium text-gray-700 mb-1.5">优先级</label>
            <div ref="priorityDropdownRef" class="relative">
              <button
                type="button"
                :class="[
                  'w-full rounded-xl border-2 pl-9 pr-8 p-2.5 text-sm text-left flex items-center transition-all',
                  currentPriority.borderClass,
                  currentPriority.textClass,
                  currentPriority.bgClass,
                ]"
                @click="priorityOpen = !priorityOpen"
              >
                <span
                  class="absolute left-3.5 top-1/2 -translate-y-1/2 w-2.5 h-2.5 rounded-full pointer-events-none"
                  :style="{ backgroundColor: currentPriority.color }"
                />
                <span class="flex-1 font-medium">{{ currentPriority.name }}</span>
                <svg
                  :class="[
                    'absolute right-3 top-1/2 -translate-y-1/2 w-4 h-4 pointer-events-none transition-transform duration-200',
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
                  class="absolute z-20 mt-1 w-full bg-white rounded-xl shadow-lg border border-gray-200 py-1.5 overflow-hidden"
                >
                  <button
                    v-for="p in PRIORITIES"
                    :key="p.value"
                    type="button"
                    :class="[
                      'w-full px-4 py-2.5 text-sm text-left flex items-center gap-3 hover:bg-gray-50 transition-colors',
                      form.Priority === p.value ? 'bg-gray-50' : '',
                    ]"
                    @click="selectPriority(p.value)"
                  >
                    <span
                      class="w-2.5 h-2.5 rounded-full flex-shrink-0"
                      :style="{ backgroundColor: p.color }"
                    />
                    <span :class="['font-medium', p.textClass]">{{ p.name }}</span>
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

          <!-- 分类 -->
          <div>
            <label class="block text-sm font-medium text-gray-700 mb-1.5">分类</label>
            <select
              v-model.number="form.CategoryID"
              class="w-full rounded-xl border-gray-200 focus:border-purple-400 focus:ring-2 focus:ring-purple-100 p-2.5 text-sm text-gray-700"
            >
              <option :value="0">无分类</option>
              <option v-for="c in sortedCategories" :key="c.ID" :value="c.ID">
                {{ c.Icon }} {{ c.Name }}
              </option>
            </select>
          </div>

          <div>
            <label class="block text-sm font-medium text-gray-700 mb-1.5">开始日期</label>
            <DatePicker v-model="form.StartDate" data-testid="start-date" />
          </div>

          <!-- 截止日期 -->
          <div>
            <label class="block text-sm font-medium text-gray-700 mb-1.5">截止日期</label>
            <DatePicker v-model="form.DueDate" data-testid="due-date" />
          </div>

          <!-- 分配给 -->
          <div v-if="auth.user?.Role !== 'child'">
            <label class="block text-sm font-medium text-gray-700 mb-1.5">分配给</label>
            <select
              v-model.number="form.AssigneeID"
              class="w-full rounded-xl border-gray-200 focus:border-purple-400 focus:ring-2 focus:ring-purple-100 p-2.5 text-sm text-gray-700"
            >
              <option v-for="u in assignableUsers" :key="u.ID" :value="u.ID">
                {{ u.DisplayName }} {{ u.ID === currentUserId ? '（我自己）' : '' }}
              </option>
            </select>
          </div>
        </div>

        <!-- 标签 -->
        <div class="pt-2">
          <label class="block text-sm font-medium text-gray-700 mb-2">标签</label>
          <div v-if="store.tags.length === 0" class="text-xs text-gray-400 py-1">
            暂无标签，可在「标签管理」中创建
          </div>
          <div v-else class="flex flex-wrap gap-2">
            <button
              v-for="tag in store.tags"
              :key="tag.ID"
              type="button"
              :class="[
                'text-xs px-3 py-1.5 rounded-full border transition-all duration-200',
                form.TagIDs.includes(tag.ID)
                  ? 'border-transparent text-white shadow-sm font-medium'
                  : 'border-gray-200 text-gray-600 hover:border-gray-300 bg-white',
              ]"
              :style="
                form.TagIDs.includes(tag.ID) ? { backgroundColor: tag.Color || '#636e72' } : {}
              "
              @click="toggleTag(tag.ID)"
            >
              #{{ tag.Name }}
            </button>
          </div>
        </div>
      </div>

      <!-- 卡片 3：高级设置 -->
      <div
        class="bg-white rounded-2xl shadow-sm border border-gray-100 overflow-hidden transition-all duration-300"
      >
        <button
          type="button"
          class="w-full flex items-center gap-3 p-5 text-sm font-medium text-gray-700 hover:bg-gray-50 transition-colors text-left"
          @click="showAdvanced = !showAdvanced"
        >
          <div class="p-1.5 bg-gray-100 rounded-lg text-gray-500">
            <svg
              :class="[
                'w-4 h-4 transition-transform duration-200',
                showAdvanced ? 'rotate-90' : '',
              ]"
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
          </div>
          <span>高级设置</span>
          <span class="text-xs font-normal text-gray-400">（重复任务、完成积分、课程联动）</span>
          <span
            v-if="advancedActive"
            class="ml-auto text-xs px-2.5 py-1 rounded-full bg-purple-100 text-purple-700 font-medium"
          >
            已启用
          </span>
        </button>

        <div
          v-show="showAdvanced"
          class="px-5 pb-5 pt-2 sm:px-8 sm:pb-8 border-t border-gray-50 space-y-6"
        >
          <!-- 重复 -->
          <div v-if="canEditRepeat">
            <RepeatPicker v-model="repeatForm" />
          </div>
          <div
            v-else-if="todo?.Template"
            class="p-3.5 bg-purple-50 rounded-xl border border-purple-100 text-sm text-purple-700"
          >
            🔁 当前重复规则：{{ repeatLabel }}
            <div class="mt-1 text-xs text-purple-500">只有重复任务的最后一次可以修改规则</div>
          </div>

          <div class="grid grid-cols-1 sm:grid-cols-2 gap-6">
            <!-- 完成积分 -->
            <div>
              <div v-if="auth.user?.Role === 'admin'">
                <label class="block text-sm font-medium text-gray-700 mb-1.5">
                  完成积分
                  <span class="text-xs font-normal text-gray-400">（完成此待办获得的积分）</span>
                </label>
                <input
                  v-model.number="form.PointsPerCompletion"
                  type="number"
                  min="0"
                  class="w-full rounded-xl border-gray-200 focus:border-purple-400 focus:ring-2 focus:ring-purple-100 p-2.5 text-sm"
                />
              </div>
              <div v-else class="text-xs text-gray-500 p-3 bg-gray-50 rounded-xl mt-6">
                💡 完成此待办可获得
                <span class="font-bold text-purple-600">{{ form.PointsPerCompletion }}</span> 积分
              </div>
            </div>

            <!-- 课程待办开关 -->
            <div>
              <label class="flex items-center gap-2 cursor-pointer mt-1 sm:mt-7">
                <input
                  v-model="form.IsCourseTask"
                  type="checkbox"
                  class="rounded text-purple-600 focus:ring-purple-500 w-4 h-4"
                />
                <span class="text-sm font-medium text-gray-700">🎓 这是课程待办</span>
              </label>
            </div>
          </div>

          <!-- 课程联动详情 -->
          <div
            v-if="form.IsCourseTask"
            class="mt-2 p-4 bg-gray-50 rounded-xl border border-gray-100 space-y-4"
          >
            <div>
              <label class="block text-sm font-medium text-gray-700 mb-1.5">关联课程</label>
              <select
                v-model.number="form.LinkedCourseID"
                :disabled="!form.AssigneeID || courses.length === 0"
                class="w-full rounded-xl border-gray-200 p-2.5 text-sm disabled:bg-gray-100 disabled:text-gray-400 disabled:cursor-not-allowed"
              >
                <option :value="0">
                  {{
                    !form.AssigneeID
                      ? '请先选择"分配给"'
                      : courses.length === 0
                        ? '该孩子暂无课程'
                        : '请选择课程'
                  }}
                </option>
                <option v-for="c in courses" :key="c.ID" :value="c.ID">
                  {{ c.CourseName }}（剩余 {{ c.RemainingHours }} 课时）
                </option>
              </select>
              <p v-if="!form.AssigneeID" class="text-xs text-red-400 mt-1.5 ml-1">
                请先在上方选择"分配给"哪个孩子
              </p>
              <p v-else-if="courses.length === 0" class="text-xs text-red-400 mt-1.5 ml-1">
                该孩子还没有任何课程，请先到课时管理中添加
              </p>
            </div>
            <div>
              <label class="block text-sm font-medium text-gray-700 mb-1.5">默认备注</label>
              <input
                v-model="form.DefaultNote"
                type="text"
                placeholder="如：画画课"
                class="w-full rounded-xl border-gray-200 p-2.5 text-sm bg-white"
              />
            </div>
          </div>
        </div>
      </div>

      <!-- 附件区 -->
      <div class="bg-white rounded-2xl shadow-sm border border-gray-100 p-6 sm:p-8">
        <AttachmentPanel
          v-if="!isNew && todo"
          :todo-id="todo.ID"
          :readonly="!auth.hasPermission('todo:upload')"
        />
        <div v-else class="text-sm text-gray-400 flex items-center gap-2">
          <span>💡</span> 附件功能在保存后可上传
        </div>
      </div>

      <!-- 底部固定操作栏 -->
      <div
        class="sticky bottom-4 z-10 bg-white/90 backdrop-blur-md rounded-2xl shadow-lg border border-gray-100 p-4 flex items-center justify-between"
      >
        <button
          class="px-5 py-2.5 rounded-xl text-sm font-medium text-gray-600 hover:bg-gray-100 transition-colors"
          @click="handleCancel"
        >
          取消
        </button>
        <button
          :disabled="saving || !form.Title.trim()"
          class="px-8 py-2.5 rounded-xl text-sm font-medium bg-purple-600 text-white hover:bg-purple-700 shadow-md shadow-purple-500/20 disabled:opacity-50 disabled:shadow-none transition-all flex items-center gap-2"
          @click="handleSave"
        >
          <svg
            v-if="saving"
            class="animate-spin h-4 w-4 text-white"
            xmlns="http://www.w3.org/2000/svg"
            fill="none"
            viewBox="0 0 24 24"
          >
            <circle
              class="opacity-25"
              cx="12"
              cy="12"
              r="10"
              stroke="currentColor"
              stroke-width="4"
            ></circle>
            <path
              class="opacity-75"
              fill="currentColor"
              d="M4 12a8 8 0 018-8V0C5.373 0 0 5.373 0 12h4zm2 5.291A7.962 7.962 0 014 12H0c0 3.042 1.135 5.824 3 7.938l3-2.647z"
            ></path>
          </svg>
          {{ saving ? '保存中...' : '保存待办' }}
        </button>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
// 这里保留你原本所有的 script setup 逻辑，完全不需要改动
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
import { formatDateOnly } from '@/utils/date'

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

// 补充 workoutItems 的接口和定义
interface WorkoutItemForm {
  ID: number
  Title: string
  Exercise: string
  Level: number
  Sets: number
  Reps: number
  Unit: string
  Modifier: string
  IsWarmup: boolean
}

// 在 const normalItems 附近加上
const workoutItems = ref<WorkoutItemForm[]>([])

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
  StartDate: '',
  DueDate: '',
  AssigneeID: 0,
  PointsPerCompletion: 1,
  IsCourseTask: false,
  LinkedCourseID: 0,
  DefaultNote: '',
  TodoType: 'normal',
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
      StartDate: t.StartDate ? t.StartDate.slice(0, 10) : '',
      DueDate: t.DueDate ? t.DueDate.slice(0, 10) : '',
      AssigneeID: t.AssigneeID,
      PointsPerCompletion: t.PointsPerCompletion ?? 1,
      IsCourseTask: t.IsCourseTask ?? false,
      LinkedCourseID: t.LinkedCourseID ?? 0,
      DefaultNote: t.DefaultNote || '',
      TodoType: t.TodoType || 'normal',
    }
    if (t.Items && t.Items.length > 0) {
      if (t.TodoType === 'workout') {
        workoutItems.value = t.Items.map((item) => {
          let meta: any = {}
          try {
            meta = JSON.parse(item.Metadata)
          } catch {
            // ignore
          }
          return {
            ID: item.ID,
            Title: item.Title,
            Exercise: meta.exercise || '未知',
            Level: meta.level || 1,
            Sets: meta.sets || 1,
            Reps: meta.reps || 10,
            Unit: meta.unit || 'reps',
            Modifier: meta.modifier || '',
            IsWarmup: meta.isWarmup || false,
          }
        })
      } else {
        // 普通任务
        normalItems.value = t.Items.map((item) => ({ Title: item.Title }))
      }
    }
  } else {
    form.value = {
      Title: '',
      Description: '',
      Priority: 0,
      // 默认选中第一个分类（如无分类则回落到 0 表示"无分类"）
      CategoryID: sortedCategories.value[0]?.ID ?? 0,
      TagIDs: [],
      StartDate: formatDateOnly(new Date()),
      DueDate: '',
      AssigneeID: currentUserId.value,
      PointsPerCompletion: rewardStore.defaultPoints,
      IsCourseTask: false,
      LinkedCourseID: 0,
      DefaultNote: '',
      TodoType: 'normal',
    }
    normalItems.value = []
    workoutItems.value = []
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

  if (form.value.StartDate && form.value.DueDate && form.value.StartDate > form.value.DueDate) {
    toast.warning('开始日期不能晚于截止日期')
    return
  }

  // 1. 构造基础数据
  const baseData: any = {
    Title: form.value.Title.trim(),
    Description: form.value.Description.trim(),
    Priority: form.value.Priority,
    CategoryID: form.value.CategoryID,
    TagIDs: form.value.TagIDs,
    StartDate: form.value.StartDate
      ? new Date(form.value.StartDate + 'T12:00:00').toISOString()
      : null,
    DueDate: form.value.DueDate ? new Date(form.value.DueDate + 'T12:00:00').toISOString() : null,
    AssigneeID: form.value.AssigneeID,
    PointsPerCompletion: form.value.PointsPerCompletion,
    IsCourseTask: form.value.IsCourseTask,
    LinkedCourseID: form.value.IsCourseTask ? form.value.LinkedCourseID : 0,
    DefaultNote: form.value.IsCourseTask ? form.value.DefaultNote : '',
    TodoType: form.value.TodoType, // ⬅️ 使用 form 里的值
  }

  // 2. 处理子任务数据
  if (form.value.TodoType === 'normal') {
    // 普通待办：提交普通子任务
    baseData.Items = normalItems.value
  } else if (form.value.TodoType === 'workout') {
    baseData.Items = workoutItems.value.map((w) => ({
      ID: w.ID, // ⚠️ 关键：需要把真实的 Item ID 传给后端
      Title: w.Title, // 把原来的 Title 传回去
      Metadata: JSON.stringify({
        type: 'workout',
        exercise: w.Exercise,
        level: w.Level,
        sets: w.Sets,
        reps: w.Reps,
        unit: w.Unit,
        modifier: w.Modifier,
        isWarmup: w.IsWarmup,
      }),
    }))
  }

  // 3. 处理重复规则
  if (canEditRepeat.value) {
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

  // 4. 提交请求
  saving.value = true
  try {
    if (isNew.value) {
      if (repeatForm.value.RepeatType !== 'none') {
        // 创建重复任务模板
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
          StartDate: baseData.StartDate ?? baseData.DueDate,
          Items: form.value.TodoType === 'normal' ? normalItems.value : [],
        })
        toast.success('重复任务已创建')
      } else {
        // 创建普通待办
        await createTodo(baseData)
        toast.success('已创建')
      }
      router.push('/todos')
    } else if (todo.value) {
      // 更新待办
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
