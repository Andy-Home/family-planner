<template>
  <Modal
    :model-value="modelValue"
    title="✏️ 编辑训练记录"
    @update:model-value="$emit('update:modelValue', $event)"
    @confirm="handleSave"
  >
    <div class="space-y-4 max-h-[70vh] overflow-y-auto pr-1">
      <!-- 日期 -->
      <div class="flex items-center gap-4">
        <label class="w-16 text-right text-sm font-medium text-gray-700 flex-shrink-0">日期</label>
        <div class="flex-1">
          <DatePicker v-model="date" />
        </div>
      </div>

      <!-- 备注 -->
      <div class="flex items-center gap-4">
        <label class="w-16 text-right text-sm font-medium text-gray-700 flex-shrink-0">备注</label>
        <input
          v-model="note"
          type="text"
          class="flex-1 rounded-xl border-gray-200 focus:border-purple-400 focus:ring-2 focus:ring-purple-200 p-2.5 text-sm"
          placeholder="可选"
        >
      </div>

      <!-- 动作分组 -->
      <div
        v-for="(ex, exIdx) in exerciseGroups"
        :key="ex.name"
        class="border border-gray-100 rounded-xl p-3 bg-gray-50/30"
      >
        <!-- 动作头部 -->
        <div class="flex items-center justify-between mb-3 flex-wrap gap-2">
          <div class="flex items-center gap-2">
            <span class="font-bold text-gray-800">{{ ex.name }}</span>
            <span class="text-xs text-gray-400">{{ ex.sets.length }} 组</span>
          </div>
          <button
            type="button"
            class="text-xs px-2.5 py-1 rounded-lg bg-orange-50 text-orange-600 hover:bg-orange-100 font-medium transition"
            title="根据本次动作的最高等级重新生成热身组"
            @click="regenerateWarmup(exIdx)"
          >
            🔄 重新生成热身
          </button>
        </div>

        <!-- Set 列表 -->
        <div class="space-y-2">
          <div
            v-for="(set, sIdx) in ex.sets"
            :key="sIdx"
            class="flex items-center gap-2 flex-wrap p-1.5 rounded-lg bg-white border border-gray-100"
          >
            <select
              v-model.number="set.Level"
              class="w-20 rounded-lg border-gray-200 p-2 text-sm"
            >
              <option
                v-for="l in LEVELS"
                :key="l.value"
                :value="l.value"
              >
                （{{ l.label }}）
              </option>
            </select>

            <template v-if="set.Unit === 'seconds'">
              <span class="text-sm text-gray-500">保持</span>
              <input
                v-model.number="set.Reps"
                type="number"
                min="1"
                class="w-20 rounded-lg border-gray-200 p-2 text-sm text-center"
              >
              <span class="text-sm text-gray-500">秒</span>
            </template>
            <template v-else>
              <input
                v-model.number="set.Sets"
                type="number"
                min="1"
                class="w-14 rounded-lg border-gray-200 p-2 text-sm text-center"
              >
              <span class="text-gray-400">×</span>
              <input
                v-model.number="set.Reps"
                type="number"
                min="1"
                class="w-14 rounded-lg border-gray-200 p-2 text-sm text-center"
              >
            </template>

            <select
              v-model="set.Modifier"
              class="w-20 rounded-lg border-gray-200 p-2 text-sm"
            >
              <option
                v-for="m in MODIFIERS"
                :key="m.value"
                :value="m.value"
              >
                {{ m.label }}
              </option>
            </select>

            <span class="text-xs text-purple-600 font-semibold ml-auto">
              {{ calculateScore(set.Level, set.Sets, set.Reps, set.Unit, set.Modifier).toFixed(1) }}
              分
            </span>

            <button
              type="button"
              class="text-red-400 hover:text-red-600 text-sm"
              @click="removeSet(exIdx, sIdx)"
            >
              🗑️
            </button>
          </div>

          <button
            type="button"
            class="text-purple-600 hover:text-purple-800 text-sm font-medium"
            @click="addSet(exIdx)"
          >
            + 添加一组
          </button>
        </div>
      </div>

      <!-- 总积分 -->
      <div class="flex items-center justify-between pt-2 border-t border-gray-100">
        <span class="text-sm text-gray-500">总积分</span>
        <span class="text-xl font-bold text-purple-600">{{ totalScore.toFixed(1) }}</span>
      </div>
    </div>
  </Modal>
</template>

<script setup lang="ts">
import { ref, computed, watch } from 'vue'
import Modal from '@/components/ui/Modal.vue'
import DatePicker from '@/components/ui/DatePicker.vue'
import { updateWorkout, type WorkoutSession } from '@/api/workout'
import {
  LEVELS,
  MODIFIERS,
  calculateScore,
  getLevelLabel,
  generateWarmupSets,
} from '@/utils/workout'
import { toast } from '@/composables/useToast'

const props = defineProps<{
  modelValue: boolean
  session: WorkoutSession | null
}>()

const emit = defineEmits<{
  (e: 'update:modelValue', value: boolean): void
  (e: 'updated'): void
}>()

interface SetForm {
  Level: number
  Sets: number
  Reps: number
  Unit: string
  Modifier: string
}

interface ExerciseGroup {
  name: string
  sets: SetForm[]
}

const date = ref('')
const note = ref('')
const exerciseGroups = ref<ExerciseGroup[]>([])

const totalScore = computed(() => {
  let sum = 0
  for (const ex of exerciseGroups.value) {
    for (const s of ex.sets) {
      sum += calculateScore(s.Level, s.Sets, s.Reps, s.Unit, s.Modifier)
    }
  }
  return sum
})

// 监听 session 变化，初始化表单
watch(
  () => props.session,
  (s) => {
    if (!s) return

    // 日期：用本地时区解析
    const d = new Date(s.Date)
    const y = d.getFullYear()
    const m = String(d.getMonth() + 1).padStart(2, '0')
    const day = String(d.getDate()).padStart(2, '0')
    date.value = `${y}-${m}-${day}`

    note.value = s.Note || ''

    // 按动作名分组
    const groups: Record<string, SetForm[]> = {}
    for (const set of s.Sets || []) {
      if (!groups[set.ExerciseName]) groups[set.ExerciseName] = []
      groups[set.ExerciseName].push({
        Level: set.Level,
        Sets: set.Sets,
        Reps: set.Reps,
        Unit: set.Unit || 'reps',
        Modifier: set.Modifier || '',
      })
    }
    exerciseGroups.value = Object.entries(groups).map(([name, sets]) => ({ name, sets }))
  },
  { immediate: true },
)

// 删除某条 set
function removeSet(exIdx: number, sIdx: number) {
  exerciseGroups.value[exIdx].sets.splice(sIdx, 1)
  // 若该动作下无 set，则移除整个动作
  if (exerciseGroups.value[exIdx].sets.length === 0) {
    exerciseGroups.value.splice(exIdx, 1)
  }
}

// 添加一组
function addSet(exIdx: number) {
  const lastSet = exerciseGroups.value[exIdx].sets.slice(-1)[0]
  exerciseGroups.value[exIdx].sets.push({
    Level: lastSet?.Level || 5,
    Sets: 1,
    Reps: lastSet?.Reps || 10,
    Unit: lastSet?.Unit || 'reps',
    Modifier: '',
  })
}

// 重新生成热身：以本次动作中的最高等级为基准
function regenerateWarmup(exIdx: number) {
  const ex = exerciseGroups.value[exIdx]
  if (ex.sets.length === 0) return

  const maxLevel = Math.max(...ex.sets.map((s) => s.Level))
  const warmups = generateWarmupSets(ex.name, maxLevel)

  if (warmups.length === 0) {
    toast.error('当前等级无热身组')
    return
  }

  const confirmMsg =
    `将以（${getLevelLabel(maxLevel)}）为基准生成热身组，\n` +
    `并移除所有等级低于（${getLevelLabel(maxLevel)}）的组。\n\n` +
    `是否继续？`
  if (!confirm(confirmMsg)) return

  // 移除所有低于 maxLevel 的 set
  const keptSets = ex.sets.filter((s) => s.Level >= maxLevel)

  const newWarmups: SetForm[] = warmups.map((w) => ({
    Level: w.Level,
    Sets: w.Sets,
    Reps: w.Reps,
    Unit: w.Unit,
    Modifier: w.Modifier,
  }))

  ex.sets = [...newWarmups, ...keptSets]
}

// 保存
async function handleSave() {
  if (!props.session?.ID) return
  if (!date.value) {
    toast.error('请选择日期')
    return
  }
  if (exerciseGroups.value.length === 0) {
    toast.error('至少需要一个动作')
    return
  }

  // 扁平化所有 set
  const flatSets: any[] = []
  for (const ex of exerciseGroups.value) {
    for (const s of ex.sets) {
      if (s.Reps <= 0) continue
      flatSets.push({
        ExerciseName: ex.name,
        Level: s.Level,
        Sets: s.Sets,
        Reps: s.Reps,
        Unit: s.Unit,
        Modifier: s.Modifier,
      })
    }
  }

  if (flatSets.length === 0) {
    toast.error('至少需要一组有效记录')
    return
  }

  try {
    await updateWorkout(props.session.ID, {
      Date: new Date(date.value + 'T12:00:00').toISOString(),
      Note: note.value,
      Sets: flatSets,
    })
    emit('updated')
    emit('update:modelValue', false)
  } catch (error: any) {
    toast.error('保存失败：' + (error.message || '未知错误'))
  }
}
</script>
