<template>
  <div class="w-full max-w-4xl mx-auto space-y-4">
    <!-- 面包屑 -->
    <div class="flex items-center gap-2 text-sm text-gray-500">
      <router-link to="/" class="hover:text-purple-600">🏠 首页</router-link>
      <span>/</span>
      <router-link to="/courses" class="hover:text-purple-600">📚 课时管理</router-link>
      <span>/</span>
      <span class="text-gray-700 font-medium">📌 待确认消耗</span>
    </div>

    <!-- 状态切换 -->
    <div class="bg-white rounded-2xl shadow-md border border-gray-100 p-2 flex items-center gap-2">
      <button
        v-for="s in statusTabs"
        :key="s.value"
        @click="switchStatus(s.value)"
        :class="[
          'flex-1 py-2.5 rounded-xl font-medium text-sm transition',
          status === s.value ? 'bg-purple-600 text-white shadow' : 'text-gray-600 hover:bg-gray-100',
        ]"
      >
        {{ s.label }}
      </button>
    </div>

    <!-- 列表 -->
    <div class="bg-white rounded-2xl shadow-sm border border-gray-100 p-4">
      <div v-if="loading" class="text-center py-8 text-gray-400">加载中...</div>
      <div v-else-if="list.length === 0" class="text-center py-12 text-gray-400">
        <div class="text-4xl mb-2">✅</div>
        <div>没有{{ statusLabel }}的记录</div>
      </div>
      <div v-else class="space-y-3">
        <div
          v-for="p in list"
          :key="p.ID"
          :class="[
            'border rounded-xl p-4',
            p.Status === 'pending' ? 'bg-orange-50/30 border-orange-100' :
            p.Status === 'confirmed' ? 'bg-green-50/30 border-green-100' :
            'bg-gray-50 border-gray-100'
          ]"
        >
          <div class="flex items-start justify-between gap-3 mb-3">
            <div class="flex-1 min-w-0">
              <div class="font-medium text-gray-800">
                {{ getTodoTitle(p.TodoID) }}
              </div>
              <div class="text-xs text-gray-500 mt-1">
                {{ getChildName(p.ChildUserID) }} · {{ formatDateTime(p.CreatedAt) }}
              </div>
            </div>
            <span
              :class="[
                'text-xs px-2 py-0.5 rounded-full font-medium',
                p.Status === 'pending' ? 'bg-orange-100 text-orange-600' :
                p.Status === 'confirmed' ? 'bg-green-100 text-green-600' :
                'bg-gray-200 text-gray-600'
              ]"
            >
              {{ statusLabelMap[p.Status] }}
            </span>
          </div>

          <!-- 编辑表单（仅 pending 时） -->
          <div v-if="p.Status === 'pending'" class="space-y-3">
            <div class="grid grid-cols-1 sm:grid-cols-2 gap-3">
              <div>
                <label class="block text-xs text-gray-500 mb-1">课程</label>
                <select v-model.number="p.CourseID" class="w-full rounded-lg border-gray-200 p-2 text-sm">
                  <option v-for="c in courses" :key="c.ID" :value="c.ID">{{ c.CourseName }}</option>
                </select>
              </div>
              <div>
                <label class="block text-xs text-gray-500 mb-1">课时数</label>
                <input v-model.number="p.Amount" type="number" step="0.5" min="0.5" class="w-full rounded-lg border-gray-200 p-2 text-sm" />
              </div>
            </div>
            <div>
              <label class="block text-xs text-gray-500 mb-1">备注</label>
              <input v-model="p.Note" type="text" class="w-full rounded-lg border-gray-200 p-2 text-sm" />
            </div>

            <div class="flex gap-2 pt-1">
              <button
                @click="handleSave(p)"
                class="px-4 py-2 rounded-lg text-sm font-medium bg-gray-100 text-gray-600 hover:bg-gray-200 transition"
              >
                💾 保存
              </button>
              <button
                @click="handleConfirm(p)"
                class="flex-1 py-2 rounded-lg text-sm font-medium bg-green-500 text-white hover:bg-green-600 transition"
              >
                ✓ 确认消耗
              </button>
              <button
                @click="handleReject(p)"
                class="flex-1 py-2 rounded-lg text-sm font-medium bg-red-50 text-red-600 hover:bg-red-100 transition"
              >
                ✗ 拒绝
              </button>
            </div>
          </div>

          <!-- 已处理：只读展示 -->
          <div v-else class="text-sm text-gray-600">
            <div><span class="text-gray-400">课程：</span>{{ getCourseName(p.CourseID) }}</div>
            <div><span class="text-gray-400">课时：</span>{{ p.Amount }}</div>
            <div><span class="text-gray-400">备注：</span>{{ p.Note || '—' }}</div>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'
import { listPending, confirmPending, rejectPending, updatePending, type PendingConsumption } from '@/api/pending'
import type { Course } from '@/types/course'
import { listUsers, type User } from '@/api/auth'
import { toast } from '@/composables/useToast'

const status = ref<'pending' | 'confirmed' | 'all'>('pending')
const list = ref<PendingConsumption[]>([])
const courses = ref<Course[]>([])
const familyUsers = ref<User[]>([])
const loading = ref(false)
const todoTitles = ref<Record<number, string>>({})

const statusTabs = [
  { value: 'pending', label: '待处理' },
  { value: 'confirmed', label: '已处理' },
  { value: 'all', label: '全部' },
]

const statusLabelMap: Record<string, string> = {
  pending: '待处理',
  confirmed: '已确认',
  rejected: '已拒绝',
}

const statusLabel = computed(() => statusTabs.find(s => s.value === status.value)?.label || '')

async function loadList() {
  loading.value = true
  try {
    list.value = await listPending(status.value)
  } catch (e: any) {
    toast.error('加载失败：' + (e.message || '未知错误'))
  } finally {
    loading.value = false
  }
}

async function switchStatus(s: string) {
  status.value = s as any
  await loadList()
}

function getChildName(id: number): string {
  const u = familyUsers.value.find(u => u.ID === id)
  return u ? u.DisplayName : '未知'
}

function getCourseName(id: number): string {
  const c = courses.value.find(c => c.ID === id)
  return c ? c.CourseName : '未知课程'
}

function getTodoTitle(id: number): string {
  return todoTitles.value[id] || `待办 #${id}`
}

async function handleSave(p: PendingConsumption) {
  try {
    await updatePending(p.ID, { CourseID: p.CourseID, Amount: p.Amount, Note: p.Note })
    toast.success('已保存')
  } catch (e: any) {
    toast.error('保存失败：' + (e.message || '未知错误'))
  }
}

async function handleConfirm(p: PendingConsumption) {
  if (!confirm(`确认消耗 ${p.Amount} 课时「${getCourseName(p.CourseID)}」吗？`)) return
  try {
    await confirmPending(p.ID)
    toast.success('已确认')
    await loadList()
  } catch (e: any) {
    toast.error('操作失败：' + (e.message || '未知错误'))
  }
}

async function handleReject(p: PendingConsumption) {
  if (!confirm('确定拒绝吗？对应待办会回退为未完成。')) return
  try {
    await rejectPending(p.ID)
    toast.success('已拒绝')
    await loadList()
  } catch (e: any) {
    toast.error('操作失败：' + (e.message || '未知错误'))
  }
}

function formatDateTime(s: string): string {
  const d = new Date(s)
  return d.toLocaleString('zh-CN', { month: 'numeric', day: 'numeric', hour: '2-digit', minute: '2-digit' })
}

onMounted(async () => {
  await Promise.all([
    loadList(),
    listUsers().then(u => { familyUsers.value = u }).catch(() => {}),
  ])
})
</script>