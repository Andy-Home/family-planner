<template>
  <div class="max-w-5xl mx-auto space-y-4">
    <div class="flex items-center gap-2 text-sm text-gray-500">
      <router-link to="/" class="hover:text-purple-600">🏠 首页</router-link>
      <span>/</span>
      <router-link to="/workouts" class="hover:text-purple-600">🏋️ 运动管理</router-link>
      <span>/</span>
      <span class="text-gray-700 font-medium">训练计划</span>
    </div>

    <div class="flex items-center justify-between">
      <h2 class="font-bold text-lg text-gray-800">📋 我的训练计划</h2>
      <div class="flex items-center gap-2">
        <label class="text-xs text-gray-600 flex items-center gap-1 cursor-pointer">
          <input v-model="includeInactive" type="checkbox" class="rounded" @change="loadPlans" />
          显示已停用
        </label>
        <router-link
          to="/workouts/plans/new"
          class="px-4 py-2 rounded-xl bg-purple-600 text-white text-sm font-medium hover:bg-purple-700 shadow-md"
        >
          ➕ 新建计划
        </router-link>
      </div>
    </div>

    <div v-if="loading" class="bg-white rounded-2xl shadow-sm border border-gray-100 p-8">
      <div class="animate-pulse space-y-3">
        <div class="h-6 bg-gray-200 rounded w-1/3" />
        <div class="h-4 bg-gray-100 rounded w-2/3" />
      </div>
    </div>

    <div
      v-else-if="plans.length === 0"
      class="bg-white rounded-2xl shadow-sm border border-gray-100 p-12 text-center text-gray-400"
    >
      <div class="text-4xl mb-2">📭</div>
      <p>还没有训练计划</p>
    </div>

    <div v-else class="grid grid-cols-1 md:grid-cols-2 gap-4">
      <div
        v-for="plan in plans"
        :key="plan.ID"
        :class="[
          'bg-white rounded-2xl shadow-sm border p-5 space-y-3 transition',
          plan.Active ? 'border-gray-100' : 'border-gray-200 opacity-70',
        ]"
      >
        <div class="flex items-start justify-between">
          <div class="flex-1">
            <h3 class="font-bold text-gray-800 text-lg">{{ plan.Name }}</h3>
            <div class="text-xs text-gray-500 mt-1 flex items-center gap-2 flex-wrap">
              <span class="px-2 py-0.5 rounded bg-purple-50 text-purple-600 font-medium">
                {{ describeFrequency(plan.Frequency) }}
              </span>
              <span class="text-gray-400">·</span>
              <span>{{ plan.Items.length }} 个动作</span>
              <span
                v-if="!plan.Active"
                class="px-2 py-0.5 rounded bg-gray-200 text-gray-600 font-medium"
                >已停用</span
              >
            </div>
          </div>
        </div>

        <div class="text-sm text-gray-600 space-y-1">
          <div
            v-for="item in plan.Items.slice(0, 3)"
            :key="item.ID"
            class="flex items-center gap-2"
          >
            <span class="text-xs px-1.5 py-0.5 rounded bg-gray-100 text-gray-600 font-mono">{{
              item.Level
            }}</span>
            <span>{{ item.ExerciseName }}</span>
            <span class="text-gray-400"
              >{{ item.Sets }}组×{{ item.Reps }}{{ item.Unit === 'seconds' ? '秒' : '' }}</span
            >
          </div>
          <div v-if="plan.Items.length > 3" class="text-xs text-gray-400">
            等 {{ plan.Items.length }} 个动作
          </div>
        </div>

        <div class="flex items-center gap-1.5 pt-2 border-t border-gray-100 flex-wrap">
          <button
            class="px-3 py-1.5 text-xs rounded-lg bg-purple-50 text-purple-600 hover:bg-purple-100 font-medium"
            @click="handleEnqueue(plan, 'today')"
          >
            排入今天
          </button>
          <button
            class="px-3 py-1.5 text-xs rounded-lg bg-gray-100 text-gray-600 hover:bg-gray-200 font-medium"
            @click="handleEnqueue(plan, 'tomorrow')"
          >
            排入明天
          </button>
          <button
            class="px-3 py-1.5 text-xs rounded-lg bg-orange-50 text-orange-600 hover:bg-orange-100 font-medium"
            @click="handleRegenerate(plan)"
          >
            重新生成今天
          </button>
          <button
            class="px-3 py-1.5 text-xs rounded-lg bg-gray-100 text-gray-600 hover:bg-gray-200 font-medium ml-auto"
            @click="goEdit(plan)"
          >
            ✏️ 编辑
          </button>
          <button
            class="px-3 py-1.5 text-xs rounded-lg bg-red-50 text-red-600 hover:bg-red-100 font-medium"
            @click="handleDelete(plan)"
          >
            🗑️ 删除
          </button>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import {
  listPlans,
  deletePlan,
  enqueuePlan,
  regenerateToday,
  type WorkoutPlan,
} from '@/api/workoutPlan'
import { toast } from '@/composables/useToast'

const router = useRouter()
const plans = ref<WorkoutPlan[]>([])
const loading = ref(false)
const includeInactive = ref(false)

function describeFrequency(freq: string): string {
  if (freq === 'daily') return '每天'
  if (freq.startsWith('every:')) return `每 ${freq.split(':')[1]} 天`
  if (freq.startsWith('weekly:'))
    return `每周 ${freq
      .split(':')[1]
      .split(',')
      .map((d) => '周' + d)
      .join('、')}`
  return freq
}

async function loadPlans() {
  loading.value = true
  try {
    plans.value = await listPlans(includeInactive.value)
  } catch (e: any) {
    toast.error('加载失败：' + (e.message || '未知错误'))
  } finally {
    loading.value = false
  }
}

function goEdit(plan: WorkoutPlan) {
  router.push(`/workouts/plans/${plan.ID}`)
}

async function handleEnqueue(plan: WorkoutPlan, date: 'today' | 'tomorrow') {
  try {
    await enqueuePlan(plan.ID, date)
    toast.success(`已排入${date === 'today' ? '今天' : '明天'}`)
    await loadPlans()
  } catch (e: any) {
    if (e.status === 409) {
      if (confirm('该计划今天已排入过，是否重新生成？')) {
        await handleRegenerate(plan)
      }
    } else {
      toast.error('排入失败：' + (e.message || '未知错误'))
    }
  }
}

async function handleRegenerate(plan: WorkoutPlan) {
  try {
    await regenerateToday(plan.ID)
    toast.success('已重新生成')
    await loadPlans()
  } catch (e: any) {
    toast.error(e.message || '生成失败')
  }
}

async function handleDelete(plan: WorkoutPlan) {
  if (!confirm(`确定删除计划「${plan.Name}」吗？\n该计划下未完成的待办也会被一并删除。`)) return
  try {
    await deletePlan(plan.ID)
    toast.success('已删除')
    await loadPlans()
  } catch (e: any) {
    toast.error('删除失败：' + (e.message || '未知错误'))
  }
}

onMounted(loadPlans)
</script>
