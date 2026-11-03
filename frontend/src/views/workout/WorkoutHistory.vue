<template>
  <div>
    <WorkoutEditModal
      v-model="showEditModal"
      :session="editingSession"
      @updated="onSessionUpdated"
    />

    <div class="max-w-5xl mx-auto space-y-4">
      <!-- 面包屑 -->
      <div class="flex items-center gap-2 text-sm text-gray-500">
        <router-link to="/" class="hover:text-purple-600">🏠 首页</router-link>
        <span>/</span>
        <router-link to="/workouts" class="hover:text-purple-600">🏋️ 运动管理</router-link>
        <span>/</span>
        <span class="text-gray-700 font-medium">历史记录</span>
      </div>

      <!-- 日期范围筛选 -->
      <div class="bg-white rounded-2xl shadow-md border border-gray-100 p-4">
        <div class="flex flex-wrap items-center gap-3">
          <label class="text-sm text-gray-600">时间范围：</label>
          <div class="flex items-center gap-2">
            <div class="w-52">
              <DatePicker v-model="startDate" @update:model-value="activeRange = null" />
            </div>
            <span class="text-gray-400">至</span>
            <div class="w-52">
              <DatePicker v-model="endDate" @update:model-value="activeRange = null" />
            </div>
          </div>
          <button
            class="px-4 py-2 rounded-xl bg-purple-600 text-white text-sm font-medium hover:bg-purple-700 transition"
            @click="loadSessions"
          >
            🔍 查询
          </button>
          <button
            :class="[
              'px-3 py-2 rounded-xl text-sm transition',
              activeRange === 30
                ? 'bg-purple-600 text-white shadow'
                : 'bg-gray-100 text-gray-700 hover:bg-gray-200',
            ]"
            @click="setQuickRange(30)"
          >
            近30天
          </button>

          <button
            :class="[
              'px-3 py-2 rounded-xl text-sm transition',
              activeRange === 90
                ? 'bg-purple-600 text-white shadow'
                : 'bg-gray-100 text-gray-700 hover:bg-gray-200',
            ]"
            @click="setQuickRange(90)"
          >
            近90天
          </button>

          <button
            :class="[
              'px-3 py-2 rounded-xl text-sm transition',
              activeRange === 0
                ? 'bg-purple-600 text-white shadow'
                : 'bg-gray-100 text-gray-700 hover:bg-gray-200',
            ]"
            @click="setQuickRange(0)"
          >
            全部
          </button>
        </div>
      </div>

      <!-- 汇总信息 -->
      <div v-if="sessions.length > 0" class="grid grid-cols-2 sm:grid-cols-4 gap-3">
        <div class="bg-white rounded-xl shadow p-4 text-center">
          <div class="text-2xl font-bold text-purple-600">
            {{ sessions.length }}
          </div>
          <div class="text-xs text-gray-500">训练次数</div>
        </div>
        <div class="bg-white rounded-xl shadow p-4 text-center">
          <div class="text-2xl font-bold text-green-600">
            {{ totalSets }}
          </div>
          <div class="text-xs text-gray-500">动作条目</div>
        </div>
        <div class="bg-white rounded-xl shadow p-4 text-center">
          <div class="text-2xl font-bold text-blue-600">
            {{ totalReps }}
          </div>
          <div class="text-xs text-gray-500">累计次数</div>
        </div>
        <div class="bg-white rounded-xl shadow p-4 text-center">
          <div class="text-2xl font-bold text-red-600">
            {{ totalScore }}
          </div>
          <div class="text-xs text-gray-500">累计积分</div>
        </div>
      </div>

      <!-- 记录列表 -->
      <div
        v-if="sessions.length === 0"
        class="bg-white rounded-2xl shadow-md border border-gray-100 p-12 text-center text-gray-400"
      >
        <div class="text-4xl mb-2">📭</div>
        <p>该时间范围内没有训练记录</p>
      </div>

      <div v-else class="space-y-3">
        <div
          v-for="session in sessions"
          :key="session.ID"
          class="bg-white rounded-2xl shadow-md border border-gray-100 overflow-hidden"
        >
          <!-- 会话头部 -->
          <div
            class="flex flex-wrap items-center justify-between gap-3 p-4 cursor-pointer hover:bg-purple-50/50 transition"
            @click="toggleSession(session.ID!)"
          >
            <div class="flex items-center gap-3">
              <span class="text-lg font-bold text-gray-800">
                📅 {{ formatDateOnly(session.Date) }}
              </span>
              <span class="text-xs text-gray-400">
                {{ getWeekday(session.Date) }}
              </span>
              <span
                v-if="session.Note"
                class="text-xs text-gray-500 bg-gray-100 px-2 py-0.5 rounded-full"
              >
                {{ session.Note }}
              </span>
            </div>
            <div class="flex items-center gap-4">
              <span class="text-sm">
                <span class="text-gray-500">积分</span>
                <span class="font-bold text-purple-600 ml-1">{{ sessionScore(session) }}</span>
              </span>
              <span class="text-sm">
                <span class="text-gray-500">动作</span>
                <span class="font-bold text-gray-700 ml-1">{{ sessionSetCount(session) }}条</span>
              </span>
              <span class="text-gray-400 text-sm">{{ expanded.has(session.ID!) ? '▲' : '▼' }}</span>
            </div>
          </div>

          <!-- 展开详情 -->
          <div v-if="expanded.has(session.ID!)" class="border-t border-gray-100 p-4 bg-gray-50/50">
            <div class="space-y-4">
              <div v-for="exName in sessionExercises(session)" :key="exName">
                <div class="flex items-center gap-2 mb-2">
                  <span class="font-bold text-sm text-gray-700">{{ exName }}</span>
                  <span class="text-xs text-purple-600 font-semibold">
                    小计 {{ exerciseScore(session, exName) }} 分
                  </span>
                </div>
                <div class="overflow-x-auto">
                  <table class="w-full text-sm">
                    <thead>
                      <tr class="text-xs text-gray-500 border-b border-gray-200">
                        <th class="text-center py-1.5 px-2 font-medium">等级</th>
                        <th class="text-left py-1.5 px-2 font-medium">动作名称</th>
                        <th class="text-center py-1.5 px-2 font-medium">组数</th>
                        <th class="text-center py-1.5 px-2 font-medium">次数</th>
                        <th class="text-center py-1.5 px-2 font-medium">修饰</th>
                        <th class="text-center py-1.5 px-2 font-medium">积分</th>
                        <th class="text-left py-1.5 px-2 font-medium">原始文本</th>
                      </tr>
                    </thead>
                    <tbody>
                      <tr
                        v-for="set in sessionSets(session, exName)"
                        :key="set.ID"
                        class="border-b border-gray-100 last:border-0 hover:bg-white/70"
                      >
                        <td class="text-center py-1.5 px-2">
                          <span
                            class="inline-block px-2 py-0.5 rounded-full bg-purple-100 text-purple-700 text-xs font-semibold"
                          >
                            （{{ getLevelLabel(set.Level) }}）
                          </span>
                        </td>
                        <td class="text-left py-1.5 px-2 text-gray-700">
                          {{ getLevelName(exName, set.Level) }}
                        </td>
                        <td class="text-center py-1.5 px-2">
                          {{ set.Sets }}
                        </td>
                        <td class="text-center py-1.5 px-2">
                          {{ set.Unit === 'seconds' ? set.Reps + '秒' : set.Reps }}
                        </td>
                        <td class="text-center py-1.5 px-2">
                          <span v-if="set.Modifier" class="text-xs text-orange-600">
                            {{ modifierLabel(set.Modifier) }}
                          </span>
                          <span v-else class="text-gray-300">—</span>
                        </td>
                        <td class="text-center py-1.5 px-2 font-semibold text-purple-600">
                          {{ setScore(set).toFixed(1) }}
                        </td>
                        <td class="text-left py-1.5 px-2 text-gray-400 text-xs">
                          {{ set.OriginalText || '—' }}
                        </td>
                      </tr>
                    </tbody>
                  </table>
                </div>
              </div>
            </div>

            <!-- 操作按钮 -->
            <div class="flex justify-end gap-2 mt-4">
              <button
                class="px-3 py-1.5 rounded-lg text-xs font-medium text-purple-600 bg-purple-50 hover:bg-purple-100 transition"
                @click="openEditModal(session)"
              >
                ✏️ 编辑本次记录
              </button>
              <button
                class="px-3 py-1.5 rounded-lg text-xs font-medium text-red-600 bg-red-50 hover:bg-red-100 transition"
                @click="handleDelete(session)"
              >
                🗑️ 删除本次记录
              </button>
            </div>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'
import { getWorkouts, deleteWorkout, type WorkoutSession, type WorkoutSet } from '@/api/workout'
import { calculateScore, getLevelLabel, getLevelName } from '@/utils/workout'
import DatePicker from '@/components/ui/DatePicker.vue'
import WorkoutEditModal from '@/views/workout/components/WorkoutEditModal.vue'
import { toast } from '@/composables/useToast'

const sessions = ref<WorkoutSession[]>([])
const expanded = ref<Set<number>>(new Set())

// 日期范围
const startDate = ref('')
const endDate = ref('')

// 加载数据
const loadSessions = async () => {
  const start = startDate.value || '2000-01-01'
  const end = endDate.value || '2099-12-31'
  try {
    sessions.value = await getWorkouts(start, end)
    // 默认展开最新的3条
    expanded.value = new Set(sessions.value.slice(0, 3).map((s) => s.ID!))
  } catch (error) {
    console.error('加载失败', error)
  }
}

const activeRange = ref<number | null>(90) // 默认 90 天

const setQuickRange = (days: number) => {
  if (days === 0) {
    startDate.value = ''
    endDate.value = ''
  } else {
    const end = new Date()
    const start = new Date()
    start.setDate(start.getDate() - days)
    startDate.value = start.toISOString().split('T')[0]
    endDate.value = end.toISOString().split('T')[0]
  }
  activeRange.value = days
  loadSessions()
}

// 展开/收起
const toggleSession = (id: number) => {
  const newSet = new Set(expanded.value)
  if (newSet.has(id)) {
    newSet.delete(id)
  } else {
    newSet.add(id)
  }
  expanded.value = newSet
}

// 从会话中提取所有动作名称（去重，保持顺序）
const sessionExercises = (session: WorkoutSession): string[] => {
  const names: string[] = []
  for (const set of session.Sets || []) {
    if (!names.includes(set.ExerciseName)) {
      names.push(set.ExerciseName)
    }
  }
  return names
}

// 某动作的所有 set
const sessionSets = (session: WorkoutSession, exerciseName: string): WorkoutSet[] => {
  return (session.Sets || []).filter((s) => s.ExerciseName === exerciseName)
}

// 单条 set 积分
const setScore = (set: WorkoutSet): number => {
  return calculateScore(set.Level, set.Sets, set.Reps, set.Unit, set.Modifier || '')
}

// 某动作的总积分
const exerciseScore = (session: WorkoutSession, exerciseName: string): string => {
  const total = sessionSets(session, exerciseName).reduce((sum, s) => sum + setScore(s), 0)
  return total.toFixed(1)
}

// 会话总积分
const sessionScore = (session: WorkoutSession): string => {
  const total = (session.Sets || []).reduce((sum, s) => sum + setScore(s), 0)
  return total.toFixed(1)
}

// 会话动作条目数
const sessionSetCount = (session: WorkoutSession): number => {
  return (session.Sets || []).length
}

// 全局统计
const totalSets = computed(() => sessions.value.reduce((sum, s) => sum + (s.Sets?.length || 0), 0))
const totalReps = computed(() =>
  sessions.value.reduce(
    (sum, s) => sum + (s.Sets || []).reduce((ss, set) => ss + set.Sets * set.Reps, 0),
    0,
  ),
)
const totalScore = computed(() =>
  Math.round(sessions.value.reduce((sum, s) => sum + parseFloat(sessionScore(s)), 0)),
)

// 日期格式化
const formatDateOnly = (dateStr: string): string => {
  const d = new Date(dateStr)
  const y = d.getFullYear()
  const m = String(d.getMonth() + 1).padStart(2, '0')
  const day = String(d.getDate()).padStart(2, '0')
  return `${y}-${m}-${day}`
}

const getWeekday = (dateStr: string): string => {
  const d = new Date(dateStr)
  const weekdays = ['周日', '周一', '周二', '周三', '周四', '周五', '周六']
  return weekdays[d.getDay()]
}

const modifierLabel = (mod: string): string => {
  const map: Record<string, string> = {
    left: '左',
    right: '右',
    fast: '快',
    weak: '弱',
  }
  return map[mod] || mod
}

// 删除
const handleDelete = async (session: WorkoutSession) => {
  if (!session.ID) return
  if (
    !confirm(`确定删除 ${formatDateOnly(session.Date)} 的训练记录吗？\n删除后可以在数据库中恢复。`)
  )
    return
  try {
    await deleteWorkout(session.ID)
    await loadSessions()
  } catch (error: any) {
    toast.error('删除失败：' + (error.message || '未知错误'))
  }
}

const showEditModal = ref(false)
const editingSession = ref<WorkoutSession | null>(null)

function openEditModal(session: WorkoutSession) {
  editingSession.value = session
  showEditModal.value = true
}

async function onSessionUpdated() {
  await loadSessions()
}

onMounted(() => {
  // 默认显示近90天
  setQuickRange(90)
})
</script>
