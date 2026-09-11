<template>
  <div class="max-w-3xl mx-auto space-y-4">

    <!-- 日期和备注 -->
    <div class="bg-white rounded-2xl shadow-md border border-gray-100 p-4 space-y-3">
      <div class="flex items-center gap-4">
        <label class="w-20 text-right text-sm font-medium text-gray-700">日期 <span class="text-red-500">*</span></label>
        <input v-model="date" type="date" class="flex-1 rounded-xl border-gray-200 focus:border-purple-400 focus:ring-2 focus:ring-purple-200 p-2.5 text-sm" />
      </div>
      <div class="flex items-center gap-4">
        <label class="w-20 text-right text-sm font-medium text-gray-700">备注</label>
        <input v-model="note" type="text" class="flex-1 rounded-xl border-gray-200 focus:border-purple-400 focus:ring-2 focus:ring-purple-200 p-2.5 text-sm" placeholder="可选" />
      </div>
    </div>

    <!-- 动作列表 -->
    <div v-for="(exercise, idx) in exercises" :key="idx" class="bg-white rounded-2xl shadow-md border border-gray-100 p-4">
      <div class="flex items-center justify-between mb-3">
        <h3 class="font-bold text-lg">{{ exercise.name }}</h3>
        <button @click="removeExercise(idx)" class="text-red-400 hover:text-red-600 text-sm">✕ 移除</button>
      </div>

      <!-- 组列表 -->
      <div class="space-y-2">
        <div v-for="(set, sIdx) in exercise.sets" :key="sIdx" class="flex items-center gap-2 flex-wrap">
          <select v-model.number="set.Level" class="w-20 rounded-lg border-gray-200 p-2 text-sm">
            <option v-for="l in LEVELS" :key="l.value" :value="l.value">（{{ l.label }}）</option>
          </select>
          <input v-model.number="set.Sets" type="number" min="1" class="w-16 rounded-lg border-gray-200 p-2 text-sm text-center" placeholder="组" />
          <span class="text-gray-400">×</span>
          <input v-model.number="set.Reps" type="number" min="1" class="w-16 rounded-lg border-gray-200 p-2 text-sm text-center" placeholder="次" />
          <select v-model="set.Modifier" class="w-24 rounded-lg border-gray-200 p-2 text-sm">
            <option v-for="m in MODIFIERS" :key="m.value" :value="m.value">{{ m.label }}</option>
          </select>
          <span class="text-xs text-purple-600 font-semibold ml-auto">
            {{ calculateScore(set.Level, set.Sets, set.Reps, set.Modifier).toFixed(1) }} 分
          </span>
          <button @click="removeSet(idx, sIdx)" class="text-red-400 hover:text-red-600 text-sm">🗑️</button>
        </div>
        <button @click="addSet(idx)" class="text-purple-600 hover:text-purple-800 text-sm font-medium">+ 添加一组</button>
      </div>
    </div>

    <!-- 添加动作 -->
    <div v-if="availableExercises.length > 0" class="bg-white rounded-2xl shadow-md border border-gray-100 p-4">
      <label class="block text-sm font-medium text-gray-700 mb-2">添加动作</label>
      <div class="flex flex-wrap gap-2">
        <button v-for="name in availableExercises" :key="name" @click="addExercise(name)"
          class="px-3 py-1.5 bg-purple-50 text-purple-700 rounded-full text-sm hover:bg-purple-100 transition">
          + {{ name }}
        </button>
      </div>
    </div>

    <!-- 底部操作栏 -->
    <div class="bg-white rounded-2xl shadow-md border border-gray-100 p-4 flex items-center justify-between sticky bottom-4">
      <div>
        <div class="text-sm text-gray-500">总积分</div>
        <div class="text-2xl font-bold text-purple-600">{{ totalScore.toFixed(1) }}</div>
      </div>
      <button @click="handleSave" :disabled="saving"
        class="py-2.5 px-6 rounded-xl font-medium transition flex items-center gap-2 bg-purple-600 text-white hover:bg-purple-700 shadow-md disabled:opacity-50">
        <span v-if="saving">保存中...</span>
        <span v-else>💾 保存记录</span>
      </button>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import { createWorkout } from '@/api/workout'
import { EXERCISES, LEVELS, MODIFIERS, calculateScore } from '@/utils/workout'

const router = useRouter()

const date = ref(new Date().toISOString().split('T')[0])
const note = ref('')
const saving = ref(false)

interface SetForm {
  Level: number
  Sets: number
  Reps: number
  Modifier: string
}

interface ExerciseForm {
  name: string
  sets: SetForm[]
}

const exercises = ref<ExerciseForm[]>([])

// 可选的新动作（排除已添加的）
const availableExercises = computed(() => {
  const added = exercises.value.map(e => e.name)
  return EXERCISES.filter(e => !added.includes(e))
})

// 总积分
const totalScore = computed(() => {
  let sum = 0
  for (const ex of exercises.value) {
    for (const s of ex.sets) {
      sum += calculateScore(s.Level, s.Sets, s.Reps, s.Modifier)
    }
  }
  return sum
})

// 默认添加第一个动作
onMounted(() => {
  addExercise('俯卧撑')
})

function addExercise(name: string) {
  exercises.value.push({
    name,
    sets: [{ Level: 5, Sets: 1, Reps: 10, Modifier: '' }],
  })
}

function removeExercise(idx: number) {
  exercises.value.splice(idx, 1)
}

function addSet(exerciseIdx: number) {
  const lastSet = exercises.value[exerciseIdx].sets.slice(-1)[0]
  exercises.value[exerciseIdx].sets.push({
    Level: lastSet?.Level || 5,
    Sets: lastSet?.Sets || 1,
    Reps: lastSet?.Reps || 10,
    Modifier: '',
  })
}

function removeSet(exerciseIdx: number, setIdx: number) {
  exercises.value[exerciseIdx].sets.splice(setIdx, 1)
  if (exercises.value[exerciseIdx].sets.length === 0) {
    exercises.value.splice(exerciseIdx, 1)
  }
}

async function handleSave() {
  if (!date.value) {
    alert('请选择日期')
    return
  }
  if (exercises.value.length === 0) {
    alert('请至少添加一个动作')
    return
  }

  // 组装数据
  const sets: any[] = []
  for (const ex of exercises.value) {
    for (const s of ex.sets) {
      if (s.Sets <= 0 || s.Reps <= 0) continue
      sets.push({
        ExerciseName: ex.name,
        Level: s.Level,
        Sets: s.Sets,
        Reps: s.Reps,
        Modifier: s.Modifier,
      })
    }
  }

  if (sets.length === 0) {
    alert('请至少填写一组有效的记录')
    return
  }

  saving.value = true
  try {
    await createWorkout({
      Date: new Date(date.value).toISOString(),
      Note: note.value,
      Sets: sets,
    })
    alert('记录保存成功！')
    router.push('/workouts')
  } catch (error: any) {
    alert('保存失败：' + (error.message || '未知错误'))
  } finally {
    saving.value = false
  }
}
</script>