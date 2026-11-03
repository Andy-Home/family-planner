<template>
  <div class="max-w-5xl mx-auto space-y-4">
    <!-- 面包屑 -->
    <div class="flex items-center gap-2 text-sm text-gray-500">
      <router-link to="/" class="hover:text-purple-600">🏠 首页</router-link>
      <span>/</span>
      <router-link to="/workouts" class="hover:text-purple-600">🏋️ 运动管理</router-link>
      <span>/</span>
      <span class="text-gray-700 font-medium">记录锻炼</span>
    </div>

    <!-- 日期和备注 -->
    <div class="bg-white rounded-2xl shadow-md border border-gray-100 p-4 space-y-3">
      <div class="flex items-center gap-4">
        <label class="w-20 text-right text-sm font-medium text-gray-700"
          >日期 <span class="text-red-500">*</span></label
        >
        <div class="flex-1">
          <DatePicker v-model="date" />
        </div>
      </div>
      <div class="flex items-center gap-4">
        <label class="w-20 text-right text-sm font-medium text-gray-700">备注</label>
        <input
          v-model="note"
          type="text"
          class="flex-1 rounded-xl border-gray-200 focus:border-purple-400 focus:ring-2 focus:ring-purple-200 p-2.5 text-sm"
          placeholder="可选"
        />
      </div>
    </div>

    <!-- 动作列表 -->
    <div
      v-for="(exercise, idx) in exercises"
      :key="idx"
      class="bg-white rounded-2xl shadow-md border border-gray-100 p-4"
    >
      <div class="flex items-center justify-between mb-3 flex-wrap gap-2">
        <div class="flex items-center gap-3 flex-wrap">
          <h3 class="font-bold text-lg">
            {{ exercise.name }}
          </h3>
          <span class="text-xs text-gray-400">
            {{ exercise.sets.length }} 组 · {{ exerciseScore(exercise).toFixed(1) }} 分
          </span>
          <span class="text-xs px-2 py-0.5 rounded-full bg-green-50 text-green-600">
            最高（{{ getLevelLabel(exercise.maxLevel) }}）{{
              getLevelName(exercise.name, exercise.maxLevel)
            }}
          </span>
        </div>
        <div class="flex items-center gap-2">
          <button
            class="text-xs px-3 py-1.5 rounded-lg bg-orange-50 text-orange-600 hover:bg-orange-100 font-medium transition"
            :title="`热身：${describeWarmup(exercise.name, exercise.maxLevel)}`"
            @click="regenerateWarmup(idx)"
          >
            🔥 生成热身
          </button>
          <button class="text-red-400 hover:text-red-600 text-sm" @click="removeExercise(idx)">
            ✕
          </button>
        </div>
      </div>

      <!-- 组列表 -->
      <div class="space-y-2">
        <div
          v-for="(set, sIdx) in exercise.sets"
          :key="sIdx"
          :class="[
            'flex items-center gap-2 flex-wrap p-1.5 rounded-lg transition',
            set.isWarmup ? 'bg-orange-50/50 border border-orange-100' : '',
          ]"
        >
          <span
            v-if="set.isWarmup"
            class="text-xs text-orange-500 font-medium w-8 text-center"
            title="热身组"
            >🔥</span
          >
          <span v-else class="w-8" />

          <select v-model.number="set.Level" class="w-20 rounded-lg border-gray-200 p-2 text-sm">
            <option v-for="l in LEVELS" :key="l.value" :value="l.value">（{{ l.label }}）</option>
          </select>

          <!-- 秒数输入（静态动作） -->
          <template v-if="set.Unit === 'seconds'">
            <span class="text-sm text-gray-500">保持</span>
            <input
              v-model.number="set.Reps"
              type="number"
              min="1"
              class="w-20 rounded-lg border-gray-200 p-2 text-sm text-center"
            />
            <span class="text-sm text-gray-500">秒</span>
          </template>

          <!-- 组×次（计次动作） -->
          <template v-else>
            <input
              v-model.number="set.Sets"
              type="number"
              min="1"
              class="w-14 rounded-lg border-gray-200 p-2 text-sm text-center"
            />
            <span class="text-gray-400">×</span>
            <input
              v-model.number="set.Reps"
              type="number"
              min="1"
              class="w-14 rounded-lg border-gray-200 p-2 text-sm text-center"
            />
          </template>

          <select v-model="set.Modifier" class="w-20 rounded-lg border-gray-200 p-2 text-sm">
            <option v-for="m in MODIFIERS" :key="m.value" :value="m.value">
              {{ m.label }}
            </option>
          </select>

          <span class="text-xs text-purple-600 font-semibold ml-auto">
            {{ calculateScore(set.Level, set.Sets, set.Reps, set.Unit, set.Modifier).toFixed(1) }}
            分
          </span>
          <button class="text-red-400 hover:text-red-600 text-sm" @click="removeSet(idx, sIdx)">
            🗑️
          </button>
        </div>
        <button
          class="text-purple-600 hover:text-purple-800 text-sm font-medium"
          @click="addSet(idx)"
        >
          + 添加一组
        </button>
      </div>
    </div>

    <!-- 添加动作 -->
    <div
      v-if="availableExercises.length > 0"
      class="bg-white rounded-2xl shadow-md border border-gray-100 p-4"
    >
      <label class="block text-sm font-medium text-gray-700 mb-2">添加动作</label>
      <div class="flex flex-wrap gap-2">
        <button
          v-for="name in availableExercises"
          :key="name"
          class="px-3 py-1.5 bg-purple-50 text-purple-700 rounded-full text-sm hover:bg-purple-100 transition"
          @click="addExercise(name)"
        >
          + {{ name }}
        </button>
      </div>
    </div>

    <!-- 底部操作栏 -->
    <div
      class="bg-white rounded-2xl shadow-md border border-gray-100 p-4 flex items-center justify-between sticky bottom-4"
    >
      <div>
        <div class="text-sm text-gray-500">总积分</div>
        <div class="text-2xl font-bold text-purple-600">
          {{ totalScore.toFixed(1) }}
        </div>
      </div>
      <button
        :disabled="saving"
        class="py-2.5 px-6 rounded-xl font-medium transition flex items-center gap-2 bg-purple-600 text-white hover:bg-purple-700 shadow-md disabled:opacity-50"
        @click="handleSave"
      >
        <span v-if="saving">保存中...</span>
        <span v-else>💾 保存记录</span>
      </button>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import { createWorkout, getMaxLevels } from '@/api/workout'
import DatePicker from '@/components/ui/DatePicker.vue'
import {
  EXERCISES,
  LEVELS,
  MODIFIERS,
  calculateScore,
  getLevelLabel,
  getLevelName,
  generateWarmupSets,
  describeWarmup,
  EXERCISE_STANDARDS,
} from '@/utils/workout'
import { toast } from '@/composables/useToast'
import { getLastSets } from '@/api/workout'

const router = useRouter()
const date = ref(new Date().toISOString().split('T')[0])
const note = ref('')
const saving = ref(false)

interface SetForm {
  Level: number
  Sets: number
  Reps: number
  Unit: string
  Modifier: string
  isWarmup?: boolean
}

interface ExerciseForm {
  name: string
  maxLevel: number
  sets: SetForm[]
}

const exercises = ref<ExerciseForm[]>([])
const maxLevelsMap = ref<Record<string, number>>({})

const availableExercises = computed(() => {
  const added = exercises.value.map((e) => e.name)
  return EXERCISES.filter((e) => !added.includes(e))
})

const totalScore = computed(() => {
  let sum = 0
  for (const ex of exercises.value) {
    for (const s of ex.sets) {
      sum += calculateScore(s.Level, s.Sets, s.Reps, s.Unit, s.Modifier)
    }
  }
  return sum
})

function exerciseScore(exercise: ExerciseForm): number {
  return exercise.sets.reduce(
    (sum, s) => sum + calculateScore(s.Level, s.Sets, s.Reps, s.Unit, s.Modifier),
    0,
  )
}

async function loadMaxLevels() {
  try {
    maxLevelsMap.value = await getMaxLevels()
  } catch (e) {
    console.warn('获取历史最高等级失败', e)
    maxLevelsMap.value = {}
  }
}

function getExerciseMaxLevel(name: string): number {
  return maxLevelsMap.value[name] || 1
}

async function addExercise(name: string) {
  const maxLevel = getExerciseMaxLevel(name)
  let sets: SetForm[] = []

  try {
    // 1. 尝试获取上次记录
    const lastSets = await getLastSets(name)
    if (lastSets && lastSets.length > 0) {
      // 直接使用上次的组数、次数、等级
      sets = lastSets.map((s) => ({
        Level: s.Level,
        Sets: s.Sets,
        Reps: s.Reps,
        Unit: s.Unit,
        Modifier: s.Modifier,
        isWarmup: false, // 历史记录里没存是否热身，统一按普通组处理
      }))
    }
  } catch (e) {
    console.warn('获取上次记录失败，使用默认生成', e)
  }

  // 2. 如果没有上次记录，走原逻辑（自动生成热身 + 正式组）
  if (sets.length === 0) {
    const warmupSets = generateWarmupSets(name, maxLevel)
    sets = warmupSets.map((w) => ({
      Level: w.Level,
      Sets: w.Sets,
      Reps: w.Reps,
      Unit: w.Unit,
      Modifier: w.Modifier,
      isWarmup: true,
    }))

    const std = EXERCISE_STANDARDS[name]?.find((s) => s.level === maxLevel)
    sets.push({
      Level: maxLevel,
      Sets: 1,
      Reps: std?.medium || 10,
      Unit: std?.unit || 'reps',
      Modifier: '',
      isWarmup: false,
    })
  }

  exercises.value.push({ name, maxLevel, sets })
}

function removeExercise(idx: number) {
  exercises.value.splice(idx, 1)
}

// 手动添加一组：默认 Modifier 为空（选 A）
function addSet(exerciseIdx: number) {
  const lastSet = exercises.value[exerciseIdx].sets.slice(-1)[0]
  exercises.value[exerciseIdx].sets.push({
    Level: lastSet?.Level || exercises.value[exerciseIdx].maxLevel,
    Sets: lastSet?.Sets || 1,
    Reps: lastSet?.Reps || 10,
    Unit: lastSet?.Unit || 'reps',
    Modifier: '',
    isWarmup: false,
  })
}

// 允许单独删除任意一组（选 A）
function removeSet(exerciseIdx: number, setIdx: number) {
  exercises.value[exerciseIdx].sets.splice(setIdx, 1)
  if (exercises.value[exerciseIdx].sets.length === 0) {
    exercises.value.splice(exerciseIdx, 1)
  }
}

function regenerateWarmup(exerciseIdx: number) {
  const exercise = exercises.value[exerciseIdx]

  // ★ 1. 找出当前正式组中的最高等级
  const formalSets = exercise.sets.filter((s) => !s.isWarmup)
  let targetLevel = exercise.maxLevel // 兜底：用历史最高

  if (formalSets.length > 0) {
    targetLevel = Math.max(...formalSets.map((s) => s.Level))
  }

  // ★ 2. 以 targetLevel 为基础生成热身
  const warmupSets = generateWarmupSets(exercise.name, targetLevel)

  if (warmupSets.length === 0) {
    alert(`当前最高等级（${getLevelLabel(targetLevel)}）无热身组`)
    return
  }

  // ★ 3. 只替换热身组，保留用户填写的正式组
  const newWarmupSets: SetForm[] = warmupSets.map((w) => ({
    Level: w.Level,
    Sets: w.Sets,
    Reps: w.Reps,
    Unit: w.Unit,
    Modifier: w.Modifier,
    isWarmup: true,
  }))

  exercise.sets = [...newWarmupSets, ...formalSets]
}

async function handleSave() {
  if (!date.value) {
    toast.error('请选择日期')
    return
  }
  if (exercises.value.length === 0) {
    toast.error('请至少添加一个动作')
    return
  }

  const sets: any[] = []
  for (const ex of exercises.value) {
    for (const s of ex.sets) {
      if (s.Reps <= 0) continue
      sets.push({
        ExerciseName: ex.name,
        Level: s.Level,
        Sets: s.Sets,
        Reps: s.Reps,
        Unit: s.Unit,
        Modifier: s.Modifier,
      })
    }
  }

  if (sets.length === 0) {
    toast.error('请至少填写一组有效记录')
    return
  }

  saving.value = true
  try {
    await createWorkout({
      Date: new Date(date.value).toISOString(),
      Note: note.value,
      Sets: sets,
    })
    toast.success('记录保存成功！')
    router.push('/workouts')
  } catch (error: any) {
    toast.error('保存失败：' + (error.message || '未知错误'))
  } finally {
    saving.value = false
  }
}

onMounted(async () => {
  await loadMaxLevels()
})
</script>
