<template>
  <div class="bg-white rounded-2xl shadow-sm border border-gray-100 p-4">
    <div class="flex items-center justify-between mb-3">
      <h3 class="font-bold text-gray-800">待确认的课时消耗</h3>
      <button
        v-if="list.length > 1"
        class="text-xs px-3 py-1.5 rounded-lg bg-green-500 text-white hover:bg-green-600 transition"
        @click="handleConfirmAll"
      >
        ✓ 全部确认
      </button>
    </div>

    <div v-if="loading" class="text-center py-8 text-gray-400">加载中...</div>
    <div v-else-if="list.length === 0" class="text-center py-12 text-gray-400">
      <div class="text-4xl mb-2">✅</div>
      <div class="text-sm">没有待处理的记录</div>
    </div>
    <div v-else class="space-y-3">
      <div
        v-for="p in list"
        :key="p.ID"
        class="border border-orange-100 bg-orange-50/30 rounded-xl p-4"
      >
        <div class="flex items-start justify-between gap-3 mb-3">
          <div class="flex-1 min-w-0">
            <div class="font-medium text-gray-800">
              {{ p.TodoTitle || `待办 #${p.TodoID}` }}
            </div>
            <div class="text-xs text-gray-500 mt-1">
              {{ p.ChildName || `孩子#${p.ChildUserID}` }} ·
              {{ formatDateTime(p.CreatedAt) }}
            </div>
          </div>
        </div>

        <div class="space-y-3">
          <div class="grid grid-cols-1 sm:grid-cols-2 gap-3">
            <div>
              <label class="block text-xs text-gray-500 mb-1">课程</label>
              <select
                v-model.number="p.CourseID"
                class="w-full rounded-lg border-gray-200 p-2 text-sm"
              >
                <option v-for="c in courses" :key="c.ID" :value="c.ID">
                  {{ c.CourseName }}
                </option>
              </select>
            </div>
            <div>
              <label class="block text-xs text-gray-500 mb-1">课时数</label>
              <input
                v-model.number="p.Amount"
                type="number"
                step="0.5"
                min="0.5"
                class="w-full rounded-lg border-gray-200 p-2 text-sm"
              />
            </div>
          </div>
          <div>
            <label class="block text-xs text-gray-500 mb-1">备注</label>
            <input
              v-model="p.Note"
              type="text"
              class="w-full rounded-lg border-gray-200 p-2 text-sm"
            />
          </div>
          <div class="flex gap-2 pt-1">
            <button
              class="px-4 py-2 rounded-lg text-sm font-medium bg-gray-100 text-gray-600 hover:bg-gray-200 transition"
              @click="handleSave(p)"
            >
              💾 保存
            </button>
            <button
              class="flex-1 py-2 rounded-lg text-sm font-medium bg-green-500 text-white hover:bg-green-600 transition"
              @click="handleConfirm(p)"
            >
              ✓ 确认消耗
            </button>
            <button
              class="flex-1 py-2 rounded-lg text-sm font-medium bg-red-50 text-red-600 hover:bg-red-100 transition"
              @click="handleReject(p)"
            >
              ✗ 拒绝
            </button>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue'
import {
  listPending,
  confirmPending,
  rejectPending,
  updatePending,
  type PendingConsumption,
} from '@/api/pending'
import { listAllCourses, type Course } from '@/api/course'
import { toast } from '@/composables/useToast'

const emit = defineEmits<{ (e: 'updated'): void }>()

const list = ref<PendingConsumption[]>([])
const courses = ref<Course[]>([])
const loading = ref(false)

async function loadList() {
  loading.value = true
  try {
    list.value = await listPending('pending')
  } catch (e: any) {
    toast.error('加载失败：' + (e.message || '未知错误'))
  } finally {
    loading.value = false
  }
}

async function loadCourses() {
  try {
    courses.value = await listAllCourses()
  } catch {
    // ignore
  }
}

async function handleSave(p: PendingConsumption) {
  try {
    await updatePending(p.ID, { CourseID: p.CourseID, Amount: p.Amount, Note: p.Note })
    toast.success('已保存')
    emit('updated') // ← 让父组件知道有修改
  } catch (e: any) {
    toast.error('保存失败：' + (e.message || '未知错误'))
  }
}

async function handleConfirm(p: PendingConsumption) {
  if (!confirm(`确认消耗 ${p.Amount} 课时吗？`)) return
  try {
    // 先把当前编辑的值落库，再确认，避免"确认旧值"
    await updatePending(p.ID, {
      CourseID: p.CourseID,
      Amount: p.Amount,
      Note: p.Note,
    })
    await confirmPending(p.ID)
    toast.success('已确认')
    await loadList()
    emit('updated')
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
    emit('updated')
  } catch (e: any) {
    toast.error('操作失败：' + (e.message || '未知错误'))
  }
}

const batchProcessing = ref(false)

async function handleConfirmAll() {
  if (batchProcessing.value) return
  if (!confirm(`确认全部 ${list.value.length} 条消耗吗？`)) return
  batchProcessing.value = true
  try {
    let success = 0
    let failed = 0
    for (const p of list.value) {
      try {
        await updatePending(p.ID, { CourseID: p.CourseID, Amount: p.Amount, Note: p.Note })
        await confirmPending(p.ID)
        success++
      } catch {
        failed++
      }
    }
    if (failed > 0) {
      toast.warning(`已确认 ${success} 条，${failed} 条失败`)
    } else {
      toast.success(`已确认 ${success} 条`)
    }
    await loadList()
    emit('updated')
  } finally {
    batchProcessing.value = false
  }
}
function formatDateTime(s: string): string {
  const d = new Date(s)
  return d.toLocaleString('zh-CN', {
    month: 'numeric',
    day: 'numeric',
    hour: '2-digit',
    minute: '2-digit',
  })
}

onMounted(async () => {
  await Promise.all([loadList(), loadCourses()])
})
</script>
