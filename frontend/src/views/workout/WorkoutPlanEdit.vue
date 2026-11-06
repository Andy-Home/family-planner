<template>
  <div class="max-w-4xl mx-auto space-y-4 pb-12">
    <div class="flex items-center gap-2 text-sm text-gray-500">
      <router-link to="/" class="hover:text-purple-600">🏠 首页</router-link>
      <span>/</span>
      <router-link to="/workouts" class="hover:text-purple-600">🏋️ 运动管理</router-link>
      <span>/</span>
      <router-link to="/workouts/plans" class="hover:text-purple-600">训练计划</router-link>
      <span>/</span>
      <span class="text-gray-700 font-medium">{{ isNew ? '新建' : '编辑' }}</span>
    </div>

    <div v-if="loading" class="bg-white rounded-2xl shadow-sm border border-gray-100 p-8">
      <div class="animate-pulse space-y-4">
        <div class="h-6 bg-gray-200 rounded w-1/3" />
        <div class="h-24 bg-gray-100 rounded" />
      </div>
    </div>

    <div v-else class="space-y-4">
      <!-- 基础信息 -->
      <div class="bg-white rounded-2xl shadow-sm border border-gray-100 p-6 space-y-4">
        <div>
          <label class="block text-sm font-medium text-gray-700 mb-1.5"
            >计划名称 <span class="text-red-500">*</span></label
          >
          <input
            v-model="form.Name"
            type="text"
            placeholder="如：推类日、晨练"
            class="w-full rounded-xl border-gray-200 focus:border-purple-400 focus:ring-2 focus:ring-purple-100 p-3 text-base"
          />
        </div>

        <div class="grid grid-cols-1 sm:grid-cols-2 gap-4">
          <div>
            <label class="block text-sm font-medium text-gray-700 mb-1.5"
              >频率 <span class="text-red-500">*</span></label
            >
            <select
              v-model="frequencyType"
              class="w-full rounded-xl border-gray-200 p-2.5 text-sm"
              @change="syncFrequency"
            >
              <option value="daily">每天</option>
              <option value="every">每 N 天</option>
              <option value="weekly">每周指定几天</option>
            </select>
          </div>
          <div v-if="frequencyType === 'every'">
            <label class="block text-sm font-medium text-gray-700 mb-1.5">间隔天数</label>
            <input
              v-model.number="everyN"
              type="number"
              min="1"
              class="w-full rounded-xl border-gray-200 p-2.5 text-sm"
              @change="syncFrequency"
            />
          </div>
          <div v-else-if="frequencyType === 'weekly'">
            <label class="block text-sm font-medium text-gray-700 mb-1.5">周几</label>
            <div class="flex gap-1">
              <button
                v-for="d in [1, 2, 3, 4, 5, 6, 7]"
                :key="d"
                type="button"
                :class="[
                  'flex-1 py-2 rounded-lg text-xs font-medium transition',
                  weeklyDays.includes(d) ? 'bg-purple-600 text-white' : 'bg-gray-100 text-gray-600',
                ]"
                @click="toggleWeekDay(d)"
              >
                {{ ['一', '二', '三', '四', '五', '六', '日'][d - 1] }}
              </button>
            </div>
          </div>
        </div>

        <div class="grid grid-cols-1 sm:grid-cols-2 gap-4">
          <div>
            <label class="block text-sm font-medium text-gray-700 mb-1.5">分类</label>
            <select
              v-model.number="form.CategoryID"
              class="w-full rounded-xl border-gray-200 p-2.5 text-sm"
            >
              <option :value="0">无分类</option>
              <option v-for="c in todoStore.categories" :key="c.ID" :value="c.ID">
                {{ c.Icon }} {{ c.Name }}
              </option>
            </select>
          </div>
          <div>
            <label class="block text-sm font-medium text-gray-700 mb-1.5">优先级</label>
            <select
              v-model.number="form.Priority"
              class="w-full rounded-xl border-gray-200 p-2.5 text-sm"
            >
              <option v-for="p in PRIORITIES" :key="p.value" :value="p.value">{{ p.name }}</option>
            </select>
          </div>
        </div>
      </div>

      <!-- 动作列表 -->
      <div class="bg-white rounded-2xl shadow-sm border border-gray-100 p-6 space-y-4">
        <div class="flex items-center justify-between">
          <h3 class="font-medium text-gray-800">动作清单</h3>
          <span class="text-xs text-gray-400">至少 1 个动作</span>
        </div>

        <div class="space-y-3">
          <div
            v-for="(item, idx) in form.Items"
            :key="idx"
            class="p-3 bg-gray-50 rounded-xl space-y-2"
          >
            <div class="flex items-center gap-2">
              <select
                v-model="item.ExerciseName"
                class="flex-1 rounded-lg border-gray-200 p-2 text-sm"
              >
                <option v-for="ex in EXERCISES" :key="ex" :value="ex">{{ ex }}</option>
              </select>
              <select
                v-model.number="item.Level"
                class="w-20 rounded-lg border-gray-200 p-2 text-sm"
              >
                <option v-for="l in LEVELS" :key="l.value" :value="l.value">
                  （{{ l.label }}）
                </option>
              </select>
              <button class="text-red-400 hover:text-red-600 text-sm px-2" @click="removeItem(idx)">
                ✕
              </button>
            </div>
            <div class="flex items-center gap-2 flex-wrap">
              <input
                v-model.number="item.Sets"
                type="number"
                min="1"
                class="w-16 rounded-lg border-gray-200 p-2 text-sm text-center"
                placeholder="组数"
              />
              <span class="text-gray-400">×</span>
              <input
                v-model.number="item.Reps"
                type="number"
                min="1"
                class="w-16 rounded-lg border-gray-200 p-2 text-sm text-center"
                placeholder="次数"
              />
              <select v-model="item.Unit" class="w-20 rounded-lg border-gray-200 p-2 text-sm">
                <option value="reps">个</option>
                <option value="seconds">秒</option>
              </select>
              <select
                v-model="item.Modifier"
                class="w-20 rounded-lg border-gray-200 p-2 text-sm"
                :disabled="isAutoUnilateral(item.ExerciseName, item.Level)"
              >
                <option value="">双侧</option>
                <option value="left">左</option>
                <option value="right">右</option>
              </select>
            </div>
          </div>
        </div>

        <button
          type="button"
          class="w-full py-2.5 rounded-xl border-2 border-dashed border-gray-200 text-gray-500 text-sm hover:border-purple-300 hover:text-purple-600 transition"
          @click="addItem"
        >
          ➕ 添加动作
        </button>
      </div>

      <!-- 底部操作 -->
      <div
        class="sticky bottom-4 bg-white/90 backdrop-blur-md rounded-2xl shadow-lg border border-gray-100 p-4 flex items-center justify-between"
      >
        <button
          class="px-5 py-2.5 rounded-xl text-sm font-medium text-gray-600 hover:bg-gray-100"
          @click="router.push('/workouts/plans')"
        >
          取消
        </button>
        <button
          :disabled="saving || !canSave"
          class="px-8 py-2.5 rounded-xl text-sm font-medium bg-purple-600 text-white hover:bg-purple-700 disabled:opacity-50 shadow-md"
          @click="handleSave"
        >
          {{ saving ? '保存中...' : '💾 保存' }}
        </button>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useTodoStore } from '@/stores/todo'
import {
  createPlan,
  updatePlan,
  getPlan,
  type UpdatePlanItemPayload,
  type CreatePlanItemPayload,
} from '@/api/workoutPlan'
import { EXERCISES, LEVELS } from '@/utils/workout'
import { PRIORITIES } from '@/utils/priority'
import { toast } from '@/composables/useToast'
import { isUnilateral } from '@/utils/workout' // 假设你有这个工具函数

const route = useRoute()
const router = useRouter()
const todoStore = useTodoStore()

const isNew = computed(() => route.path === '/workouts/plans/new')
const loading = ref(false)
const saving = ref(false)

const form = ref({
  Name: '',
  CategoryID: 0,
  Priority: 0,
  Items: [] as UpdatePlanItemPayload[],
})

// 频率相关
const frequencyType = ref<'daily' | 'every' | 'weekly'>('daily')
const everyN = ref(2)
const weeklyDays = ref<number[]>([1])

function syncFrequency() {
  // 保存时用
}

// 辅助判断：该动作在当前等级下是否必须由系统自动拆分
function isAutoUnilateral(exercise: string, level: number) {
  return isUnilateral(exercise, level)
}

function toggleWeekDay(d: number) {
  const idx = weeklyDays.value.indexOf(d)
  if (idx >= 0) weeklyDays.value.splice(idx, 1)
  else weeklyDays.value.push(d)
}

const canSave = computed(() => {
  return form.value.Name.trim() !== '' && form.value.Items.length > 0
})

function addItem() {
  form.value.Items.push({
    ID: 0,
    ExerciseName: EXERCISES[0],
    Level: 1,
    Sets: 1,
    Reps: 10,
    Unit: 'reps',
    Modifier: '',
  })
}

function removeItem(idx: number) {
  form.value.Items.splice(idx, 1)
}

function getFrequency(): string {
  if (frequencyType.value === 'daily') return 'daily'
  if (frequencyType.value === 'every') return `every:${everyN.value}`
  if (frequencyType.value === 'weekly') return `weekly:${weeklyDays.value.sort().join(',')}`
  return 'daily'
}

async function loadPlan() {
  if (isNew.value) {
    addItem()
    return
  }
  const id = Number(route.params.id)
  if (!id) {
    router.replace('/workouts/plans')
    return
  }
  loading.value = true
  try {
    const plan = await getPlan(id)
    form.value.Name = plan.Name
    form.value.CategoryID = plan.CategoryID
    form.value.Priority = plan.Priority
    form.value.Items = plan.Items.map((i) => ({
      ID: i.ID,
      ExerciseName: i.ExerciseName,
      Level: i.Level,
      Sets: i.Sets,
      Reps: i.Reps,
      Unit: i.Unit,
      Modifier: i.Modifier,
    }))

    // 解析频率
    const freq = plan.Frequency
    if (freq === 'daily') frequencyType.value = 'daily'
    else if (freq.startsWith('every:')) {
      frequencyType.value = 'every'
      everyN.value = Number(freq.split(':')[1])
    } else if (freq.startsWith('weekly:')) {
      frequencyType.value = 'weekly'
      weeklyDays.value = freq.split(':')[1].split(',').map(Number)
    }
  } catch (e: any) {
    toast.error('加载失败：' + (e.message || '未知错误'))
    router.replace('/workouts/plans')
  } finally {
    loading.value = false
  }
}

async function handleSave() {
  if (!canSave.value) return

  // 检查是否有重复的动作名
  const exerciseNames = form.value.Items.map((i) => i.ExerciseName)
  const uniqueNames = new Set(exerciseNames)
  if (uniqueNames.size !== exerciseNames.length) {
    toast.warning('同一个动作只能在计划中出现一次（系统会自动处理单侧/双侧），请删除多余的重复项')
    return
  }

  saving.value = true
  try {
    const freq = getFrequency()
    if (isNew.value) {
      await createPlan({
        Name: form.value.Name.trim(),
        Frequency: freq,
        CategoryID: form.value.CategoryID,
        Priority: form.value.Priority,
        Items: form.value.Items.map<CreatePlanItemPayload>((i) => ({
          ExerciseName: i.ExerciseName,
          Level: i.Level,
          Sets: i.Sets,
          Reps: i.Reps,
          Unit: i.Unit,
          Modifier: i.Modifier,
        })),
      })
      toast.success('已创建')
    } else {
      const id = Number(route.params.id)
      await updatePlan(id, {
        Name: form.value.Name.trim(),
        Frequency: freq,
        CategoryID: form.value.CategoryID,
        Priority: form.value.Priority,
        Active: true,
        Items: form.value.Items,
      })
      toast.success('已保存')
    }
    router.push('/workouts/plans')
  } catch (e: any) {
    toast.error('保存失败：' + (e.message || '未知错误'))
  } finally {
    saving.value = false
  }
}

onMounted(async () => {
  await todoStore.loadCategories().catch(() => {})
  await loadPlan()
})
</script>
