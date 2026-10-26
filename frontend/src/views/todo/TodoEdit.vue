<template>
    <div class="w-full max-w-3xl mx-auto space-y-4">
        <!-- 面包屑 -->
        <div class="flex items-center gap-2 text-sm text-gray-500">
            <router-link to="/" class="hover:text-purple-600">🏠 首页</router-link>
            <span>/</span>
            <router-link to="/todos" class="hover:text-purple-600">📝 待办事项</router-link>
            <span>/</span>
            <span class="text-gray-700 font-medium">{{ isNew ? '新建' : '编辑' }}</span>
        </div>

        <!-- 加载中 -->
        <div v-if="loading" class="bg-white rounded-2xl shadow-sm border border-gray-100 p-6">
            <div class="animate-pulse space-y-3">
                <div class="h-6 bg-gray-200 rounded w-1/2"></div>
                <div class="h-3 bg-gray-100 rounded w-full"></div>
            </div>
        </div>

        <!-- 表单 -->
        <div v-else class="bg-white rounded-2xl shadow-sm border border-gray-100 p-6 space-y-5">

            <!-- 待办类型选择（仅新建时显示，编辑时不允许改类型） -->
            <div v-if="isNew" class="flex items-center gap-4">
                <label class="w-20 text-right text-sm font-medium text-gray-700 flex-shrink-0">类型</label>
                <div class="flex-1 flex gap-2">
                    <button type="button" @click="setTodoType('normal')" :class="[
                        'flex-1 py-2.5 rounded-xl text-sm font-medium border-2 transition',
                        form.TodoType === 'normal'
                            ? 'bg-purple-600 text-white border-purple-600 shadow-sm'
                            : 'bg-white text-gray-600 border-gray-200 hover:border-purple-300',
                    ]">
                        📝 普通待办
                    </button>
                    <button type="button" @click="setTodoType('workout')" :class="[
                        'flex-1 py-2.5 rounded-xl text-sm font-medium border-2 transition',
                        form.TodoType === 'workout'
                            ? 'bg-purple-600 text-white border-purple-600 shadow-sm'
                            : 'bg-white text-gray-600 border-gray-200 hover:border-purple-300',
                    ]">
                        🏋️ 锻炼待办
                    </button>
                </div>
            </div>

            <!-- 标题 -->
            <div>
                <label class="block text-sm font-medium text-gray-700 mb-1">
                    标题 <span class="text-red-500">*</span>
                </label>
                <input v-model="form.Title" type="text" placeholder="要做什么？"
                    class="w-full rounded-xl border-gray-200 focus:border-purple-400 focus:ring-2 focus:ring-purple-200 p-3 text-base" />
            </div>

            <!-- 描述 -->
            <div>
                <label class="block text-sm font-medium text-gray-700 mb-1">描述</label>
                <textarea v-model="form.Description" rows="4" placeholder="补充说明（可选）"
                    class="w-full rounded-xl border-gray-200 focus:border-purple-400 focus:ring-2 focus:ring-purple-200 p-3 text-base"></textarea>
            </div>

            <!-- ============ 普通待办：子任务编辑区 ============ -->
            <div v-if="form.TodoType === 'normal'" class="flex items-start gap-4">
                <label class="w-20 text-right text-sm font-medium text-gray-700 flex-shrink-0 pt-2">子任务</label>
                <div class="flex-1 space-y-2">
                    <!-- 列表渲染，支持删除 -->
                    <div v-if="normalItems.length > 0" class="space-y-1.5 mb-2">
                        <div v-for="(item, idx) in normalItems" :key="idx"
                            class="flex items-center gap-2 p-2 bg-gray-50 rounded-lg">
                            <!-- 内容可编辑 -->
                            <input v-model="item.Title" type="text"
                                class="flex-1 bg-transparent border-b border-gray-200 text-sm focus:outline-none focus:border-purple-400 p-1" />
                            <button @click="normalItems.splice(idx, 1)"
                                class="text-red-400 hover:text-red-600 text-sm">✕</button>
                        </div>
                    </div>
                    <!-- 新增输入框 -->
                    <div class="flex items-center gap-2">
                        <input v-model="newItemTitle" type="text" placeholder="添加子任务，如：西红柿" @keyup.enter="addNormalItem"
                            class="flex-1 rounded-xl border-gray-200 p-2.5 text-sm" />
                        <button @click="addNormalItem" type="button"
                            class="px-4 py-2.5 rounded-xl bg-gray-100 text-gray-700 text-sm hover:bg-gray-200 transition">添加</button>
                    </div>
                </div>
            </div>

            <!-- ============ 锻炼待办：动作与组数编辑区 ============ -->
            <div v-if="form.TodoType === 'workout'" class="flex items-start gap-4">
                <label class="w-20 text-right text-sm font-medium text-gray-700 flex-shrink-0 pt-2">动作清单</label>
                <div class="flex-1 space-y-3">
                    <!-- 已选动作与组数列表 -->
                    <div v-if="workoutItems.length > 0" class="space-y-2 mb-2">
                        <div v-for="(item, idx) in workoutItems" :key="idx"
                            class="flex items-center gap-2 p-2 bg-gray-50 rounded-lg">
                            <span class="text-sm font-medium text-purple-700 w-16">{{ item.Exercise }}</span>
                            <input v-model.number="item.Sets" type="number" min="1"
                                class="w-16 border rounded p-1 text-center text-sm" placeholder="组数" />
                            <span class="text-gray-400">×</span>
                            <input v-model.number="item.Reps" type="number" min="1"
                                class="w-16 border rounded p-1 text-center text-sm" placeholder="次数" />
                            <span class="text-gray-500 text-xs">{{ item.Unit === 'seconds' ? '秒' : '个' }}</span>
                            <button @click="workoutItems.splice(idx, 1)"
                                class="text-red-400 hover:text-red-600 text-sm ml-auto">✕</button>
                        </div>
                    </div>

                    <!-- 选择新动作 -->
                    <div class="flex flex-wrap gap-2">
                        <button v-for="ex in EXERCISES" :key="ex" type="button" @click="toggleExercise(ex)"
                            :class="['px-3 py-1.5 rounded-lg text-sm font-medium border transition',
                                selectedExercises.includes(ex) ? 'bg-purple-600 text-white border-purple-600' : 'bg-white text-gray-600 border-gray-200']">
                            + {{ ex }}
                        </button>
                    </div>
                    <p class="text-xs text-gray-400">💡 勾选动作后，后端会自动生成热身和正式组。你可以在上方修改组数和次数</p>
                </div>
            </div>

            <!-- 优先级 -->
            <div>
                <label class="block text-sm font-medium text-gray-700 mb-2">优先级</label>
                <div class="grid grid-cols-2 sm:grid-cols-4 gap-2">
                    <button v-for="p in PRIORITIES" :key="p.value" type="button" @click="form.Priority = p.value"
                        :class="[
                            'flex items-center gap-2 p-3 rounded-xl border-2 transition text-left',
                            form.Priority === p.value
                                ? [p.borderClass, p.bgClass]
                                : 'border-gray-100 bg-white hover:border-gray-200',
                        ]">
                        <span class="w-3 h-3 rounded-full flex-shrink-0" :style="{ backgroundColor: p.color }"></span>
                        <span
                            :class="['text-xs font-medium', form.Priority === p.value ? p.textClass : 'text-gray-700']">
                            {{ p.name }}
                        </span>
                    </button>
                </div>
            </div>

            <!-- 分类 + 截止日期 -->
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

            <!-- 分配给 -->
            <div v-if="auth.user?.Role !== 'child'">
                <label class="block text-sm font-medium text-gray-700 mb-1">分配给</label>
                <select v-model.number="form.AssigneeID"
                    class="w-full rounded-xl border-gray-200 focus:border-purple-400 focus:ring-2 focus:ring-purple-200 p-2.5 text-sm">
                    <option v-for="u in assignableUsers" :key="u.ID" :value="u.ID">
                        {{ u.DisplayName }} {{ u.ID === currentUserId ? '（我自己）' : '' }}
                    </option>
                </select>
            </div>

            <!-- 重复 -->
            <div v-if="canEditRepeat">
                <RepeatPicker v-model="repeatForm" />
            </div>
            <div v-else-if="todo?.Template"
                class="p-3 bg-purple-50 rounded-xl border border-purple-100 text-xs text-purple-700">
                🔁 当前重复规则：{{ repeatLabel }}
                <div class="mt-1 text-purple-500">只有重复任务的最后一次可以修改规则</div>
            </div>

            <!-- 附件（仅编辑已有任务时） -->
            <AttachmentPanel v-if="!isNew && todo" :todo-id="todo.ID" :readonly="!auth.hasPermission('todo:upload')" />
            <div v-else class="text-xs text-gray-400 p-3 bg-gray-50 rounded-lg">
                💡 附件功能在保存后可上传
            </div>

            <!-- 完成积分（仅 admin） -->
            <div v-if="auth.user?.Role === 'admin'">
                <label class="block text-sm font-medium text-gray-700 mb-1">
                    完成积分
                    <span class="text-xs font-normal text-gray-400">（完成此待办获得的积分）</span>
                </label>
                <input v-model.number="form.PointsPerCompletion" type="number" min="0"
                    class="w-full rounded-xl border-gray-200 focus:border-purple-400 focus:ring-2 focus:ring-purple-200 p-2.5 text-sm" />
            </div>
            <div v-else class="text-xs text-gray-400 p-2 bg-gray-50 rounded-lg">
                💡 完成此待办可获得 {{ form.PointsPerCompletion }} 积分
            </div>

            <!-- 课程待办 -->
            <div class="border-t border-gray-100 pt-4">
                <label class="flex items-center gap-2 cursor-pointer">
                    <input type="checkbox" v-model="form.IsCourseTask" class="rounded" />
                    <span class="text-sm font-medium text-gray-700">🎓 这是课程待办</span>
                </label>
                <p class="text-xs text-gray-400 mt-1 ml-6">完成后会生成待确认的课时消耗记录</p>

                <div v-if="form.IsCourseTask" class="mt-3 ml-6 space-y-3">
                    <div>
                        <label class="block text-sm font-medium text-gray-700 mb-1">关联课程</label>
                        <select v-model.number="form.LinkedCourseID"
                            :disabled="!form.AssigneeID || courses.length === 0"
                            class="w-full rounded-xl border-gray-200 p-2.5 text-sm disabled:bg-gray-50 disabled:cursor-not-allowed">
                            <option :value="0">
                                {{ !form.AssigneeID ? '请先选择"分配给"' : courses.length === 0 ? '该孩子暂无课程' : '请选择' }}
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
                        <input v-model="form.DefaultNote" type="text" placeholder="如：画画课"
                            class="w-full rounded-xl border-gray-200 p-2.5 text-sm" />
                    </div>
                </div>
            </div>

            <!-- 保存/取消 -->
            <div class="pt-4 border-t border-gray-100 flex items-center justify-end gap-2">
                <button @click="handleCancel"
                    class="px-4 py-2 rounded-xl text-sm font-medium text-gray-600 bg-gray-100 hover:bg-gray-200 transition">
                    取消
                </button>
                <button @click="handleSave" :disabled="saving"
                    class="px-6 py-2 rounded-xl text-sm font-medium bg-purple-600 text-white hover:bg-purple-700 shadow-md disabled:opacity-50">
                    {{ saving ? '保存中...' : '💾 保存' }}
                </button>
            </div>
        </div>
    </div>
</template>

<script setup lang="ts">
import { ref, computed, watch, onMounted } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useAuthStore } from '@/stores/auth'
import { useTodoStore } from '@/stores/todo'
import { useRewardStore } from '@/stores/reward'
import { listUsers, type User } from '@/api/auth'
import { getTodo, createTodo, updateTodo, createTemplate, type Todo, type TodoItemPayload } from '@/api/todo'
import { listAllCourses, getCoursesByChild, type Course } from '@/api/course'
import { toast } from '@/composables/useToast'
import { PRIORITIES } from '@/utils/priority'
import { emptyRepeatForm, validateRepeatForm, getRepeatLabel, type RepeatForm } from '@/utils/repeat'
import DatePicker from '@/components/ui/DatePicker.vue'
import RepeatPicker from '@/views/todo/components/RepeatPicker.vue'
import AttachmentPanel from '@/views/todo/components/AttachmentPanel.vue'

const route = useRoute()
const router = useRouter()
const auth = useAuthStore()
const store = useTodoStore()
const rewardStore = useRewardStore()
// 动作列表（与后端一致）
const EXERCISES = ['俯卧撑', '举腿', '引体向上', '深蹲', '桥', '倒立撑']

const courses = ref<Course[]>([])
const isNew = computed(() => route.path === '/todos/new')
const loading = ref(false)
const saving = ref(false)
const todo = ref<Todo | null>(null)
const familyUsers = ref<User[]>([])
const assigneeCourses = ref<Course[]>([])

const currentUserId = computed(() => auth.user?.ID || 0)

const assignableUsers = computed(() => {
    if (auth.user?.Role === 'child') {
        return familyUsers.value.filter(u => u.ID === currentUserId.value)
    }
    return familyUsers.value
})

const canEditRepeat = computed(() => {
    if (isNew.value) return true
    if (todo.value && todo.value.TemplateID > 0 && !todo.value.Completed && !todo.value.Abandoned) return true
    return false
})

const repeatLabel = computed(() => {
    if (!todo.value?.Template) return ''
    return getRepeatLabel(todo.value.Template)
})

const form = ref({
    Title: '',
    Description: '',
    TodoType: 'normal',
    Priority: 2,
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

// 普通待办子任务
const newItemTitle = ref('')
const normalItems = ref<TodoItemPayload[]>([])
const workoutItems = ref<{ Exercise: string; Sets: number; Reps: number; Unit: string }[]>([])

// 锻炼待办选中的动作
const selectedExercises = ref<string[]>([])


// 切换类型
function setTodoType(type: string) {
    form.value.TodoType = type
    // 清空另一类型的专属数据
    if (type === 'normal') {
        selectedExercises.value = []
    } else {
        normalItems.value = []
        form.value.IsCourseTask = false // 锻炼待办不支持课程联动
    }
}

// 普通子任务操作
function addNormalItem() {
    const title = newItemTitle.value.trim()
    if (!title) return
    normalItems.value.push({ Title: title })
    newItemTitle.value = ''
}

// 锻炼动作操作
function toggleExercise(ex: string) {
    const idx = selectedExercises.value.indexOf(ex)
    if (idx >= 0) selectedExercises.value.splice(idx, 1)
    else selectedExercises.value.push(ex)
}

// 根据当前承担人加载可选的课程（用于课程待办）
watch(
    () => form.value.AssigneeID,
    async (newId) => {
        if (form.value.IsCourseTask && newId) {
            try {
                assigneeCourses.value = await listAllCourses().then(courses => courses.filter(c => c.ChildUserID === newId))
                if (!assigneeCourses.value.find(c => c.ID === form.value.LinkedCourseID)) {
                    form.value.LinkedCourseID = 0
                }
            } catch (e) {
                console.error(e)
            }
        }
    }
)

// 定义 Workout Metadata 的类型
interface WorkoutMeta {
  type: string
  exercise: string
  sets: number
  reps: number
  unit: string
  modifier?: string
  level?: number
}

function initFormFromTodo(t: Todo | null) {
    if (t) {
        form.value = {
            Title: t.Title,
            Description: t.Description || '',
            TodoType: t.TodoType || 'normal',
            Priority: t.Priority,
            CategoryID: t.CategoryID || 0,
            TagIDs: (t.Tags || []).map(tag => tag.ID),
            DueDate: t.DueDate ? t.DueDate.slice(0, 10) : '',
            AssigneeID: t.AssigneeID,
            PointsPerCompletion: t.PointsPerCompletion ?? 1,
            IsCourseTask: t.IsCourseTask ?? false,
            LinkedCourseID: t.LinkedCourseID ?? 0,
            DefaultNote: t.DefaultNote || '',
        }
        // 编辑模式下，如果后端没返回 Items，暂时不处理
        if (t.Items && t.Items.length > 0) {
            if (t.TodoType === 'workout') {
                // 解析锻炼数据
                workoutItems.value = t.Items.map(item => {
                    let meta = {} as WorkoutMeta 
                    try { meta = JSON.parse(item.Metadata) } catch (e) { }
                    return {
                        Exercise: meta.exercise || '未知',
                        Sets: meta.sets || 1,
                        Reps: meta.reps || 10,
                        Unit: meta.unit || 'reps'
                    }
                })
            } else {
                // 普通任务
                normalItems.value = t.Items.map(item => ({ Title: item.Title }))
            }
        }
    } else {
        form.value = {
            Title: '',
            Description: '',
            TodoType: 'normal',
            Priority: 2,
            CategoryID: 0,
            TagIDs: [],
            DueDate: '',
            AssigneeID: currentUserId.value,
            PointsPerCompletion: rewardStore.defaultPoints,
            IsCourseTask: false,
            LinkedCourseID: 0,
            DefaultNote: '',
        }
    }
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
        // 如果之前关联的课程不在新列表里，清空选择
        if (form.value.LinkedCourseID > 0 && !courses.value.find(c => c.ID === form.value.LinkedCourseID)) {
            form.value.LinkedCourseID = 0
        }
    }
)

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

function toggleTag(id: number) {
    const idx = form.value.TagIDs.indexOf(id)
    if (idx >= 0) form.value.TagIDs.splice(idx, 1)
    else form.value.TagIDs.push(id)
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
    if (form.value.TodoType === 'workout' && selectedExercises.value.length === 0) {
        toast.warning('请至少选择一个锻炼动作')
        return
    }

    let submitItems: TodoItemPayload[] = []

    if (form.value.TodoType === 'workout') {
        // 锻炼任务：把用户修改后的组数和次数传给后端
        submitItems = workoutItems.value.map(w => ({
            Title: w.Exercise,
            Metadata: JSON.stringify({
                type: 'workout',
                exercise: w.Exercise,
                sets: w.Sets,
                reps: w.Reps,
                unit: w.Unit
            })
        }))
    } else {
        // 普通任务
        submitItems = normalItems.value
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
        TodoType: form.value.TodoType,
        Items: submitItems,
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
                // 重复任务（模板）
                const err = validateRepeatForm(repeatForm.value)
                if (err) { toast.warning(err); saving.value = false; return }

                await createTemplate({
                    ...baseData,
                    RepeatType: repeatForm.value.RepeatType,
                    RepeatInterval: repeatForm.value.RepeatInterval,
                    RepeatDaysOfWeek: repeatForm.value.RepeatDaysOfWeek,
                    RepeatDaysOfMonth: repeatForm.value.RepeatDaysOfMonth,
                    StartDate: baseData.DueDate,
                    // 如果是锻炼，传动作名；如果是普通，暂不支持带子任务的模板
                    Exercises: form.value.TodoType === 'workout' ? selectedExercises.value : [],
                })
                toast.success('重复任务已创建')
            } else {
                // 一次性任务
                await createTodo({
                    ...baseData,
                    // 普通任务传 Items，锻炼任务把选中的动作作为 Items 的 Title 传给后端处理
                    Items: form.value.TodoType === 'workout'
                        ? selectedExercises.value.map(ex => ({ Title: ex }))
                        : normalItems.value,
                })
                toast.success('已创建')
            }
            router.push('/todos')
        } else if (todo.value) {
            // 编辑模式暂时不支持修改子任务（可以后续加）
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
    await Promise.all([
        store.loadCategories(),
        store.loadTags(),
        listUsers().then(u => { familyUsers.value = u }).catch(() => { }),
        loadTodo(),
    ])
    await rewardStore.loadSettings()
    await loadCoursesForAssignee()
})
</script>