<template>
  <div class="max-w-2xl mx-auto space-y-4">
    <!-- 面包屑 -->
    <div class="flex items-center gap-2 text-sm text-gray-500">
      <router-link to="/" class="hover:text-purple-600">🏠 首页</router-link>
      <span>/</span>
      <router-link to="/courses" class="hover:text-purple-600">📚 课时管理</router-link>
      <span>/</span>
      <span class="text-gray-700 font-medium">添加课程</span>
    </div>

    <div class="bg-white rounded-2xl shadow-lg border border-gray-100 p-6">
      <h1 class="text-xl font-bold mb-6 flex items-center gap-2">
        <span class="text-2xl">➕</span> 添加课程
      </h1>

      <form @submit.prevent="handleSubmit" class="space-y-4">
        <!-- 课程名称 -->
        <div class="flex items-center gap-4">
          <label class="w-24 text-right text-sm font-medium text-gray-700 flex-shrink-0">
            课程名称 <span class="text-red-500">*</span>
          </label>
          <input
            v-model="form.CourseName"
            type="text"
            placeholder="例如：英语、击剑"
            class="flex-1 rounded-xl border-gray-200 focus:border-purple-400 focus:ring-2 focus:ring-purple-200 p-2.5 text-sm"
            required
          />
        </div>

        <!-- 总课时 -->
        <div class="flex items-center gap-4">
          <label class="w-24 text-right text-sm font-medium text-gray-700 flex-shrink-0">
            总课时 <span class="text-red-500">*</span>
          </label>
          <input
            v-model.number="form.TotalHours"
            type="number"
            step="0.5"
            min="0.5"
            class="flex-1 rounded-xl border-gray-200 focus:border-purple-400 focus:ring-2 focus:ring-purple-200 p-2.5 text-sm"
            required
          />
        </div>

        <!-- 总价 -->
        <div class="flex items-center gap-4">
          <label class="w-24 text-right text-sm font-medium text-gray-700 flex-shrink-0">
            总价 (¥) <span class="text-red-500">*</span>
          </label>
          <input
            v-model.number="form.TotalPrice"
            type="number"
            step="0.01"
            min="0"
            class="flex-1 rounded-xl border-gray-200 focus:border-purple-400 focus:ring-2 focus:ring-purple-200 p-2.5 text-sm"
            required
          />
        </div>

        <div v-if="form.TotalHours && form.TotalPrice" class="flex items-center gap-4">
          <div class="w-24"></div>
          <div class="flex-1 text-sm text-gray-500 bg-gray-50 p-2.5 rounded-xl">
            单价：¥{{ (form.TotalPrice / form.TotalHours).toFixed(2) }} / 节
          </div>
        </div>

        <!-- 孩子多选 -->
        <div class="flex items-start gap-4">
          <label class="w-24 text-right text-sm font-medium text-gray-700 flex-shrink-0 pt-2">
            分配给 <span class="text-red-500">*</span>
          </label>
          <div class="flex-1">
            <div v-if="childUsers.length === 0" class="text-sm text-gray-400 bg-yellow-50 p-3 rounded-xl">
              还没有孩子账号，请先到用户管理中添加
            </div>
            <div v-else class="flex flex-wrap gap-2">
              <button
                v-for="c in childUsers"
                :key="c.ID"
                type="button"
                @click="toggleChild(c.ID)"
                :class="[
                  'px-4 py-2 rounded-xl text-sm font-medium border transition',
                  form.ChildUserIDs.includes(c.ID)
                    ? 'bg-purple-600 text-white border-purple-600 shadow-sm'
                    : 'bg-white text-gray-600 border-gray-200 hover:border-purple-300',
                ]"
              >
                {{ c.DisplayName }}
              </button>
            </div>
            <p class="text-xs text-gray-400 mt-2">
              已选 {{ form.ChildUserIDs.length }} 个孩子，将为每个孩子创建独立课程
            </p>
          </div>
        </div>

        <!-- 老师 -->
        <div class="flex items-center gap-4">
          <label class="w-24 text-right text-sm font-medium text-gray-700 flex-shrink-0">
            老师 / 机构
          </label>
          <input
            v-model="form.Teacher"
            type="text"
            class="flex-1 rounded-xl border-gray-200 focus:border-purple-400 focus:ring-2 focus:ring-purple-200 p-2.5 text-sm"
          />
        </div>

        <!-- 地点 -->
        <div class="flex items-center gap-4">
          <label class="w-24 text-right text-sm font-medium text-gray-700 flex-shrink-0">
            上课地点
          </label>
          <input
            v-model="form.Location"
            type="text"
            class="flex-1 rounded-xl border-gray-200 focus:border-purple-400 focus:ring-2 focus:ring-purple-200 p-2.5 text-sm"
          />
        </div>

        <!-- 提交 -->
        <div class="flex items-center gap-4 pt-2">
          <div class="w-24"></div>
          <button
            type="submit"
            :disabled="submitting || form.ChildUserIDs.length === 0"
            class="flex-1 py-2.5 px-4 rounded-xl font-medium transition flex items-center justify-center gap-2 bg-purple-600 text-white hover:bg-purple-700 shadow-md disabled:opacity-50"
          >
            {{ submitting ? '创建中...' : '创建课程' }}
          </button>
        </div>
      </form>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import { toast } from '@/composables/useToast'
import { batchCreateCourse } from '@/api/course'
import { listUsers, type User } from '@/api/auth'

const router = useRouter()

const childUsers = ref<User[]>([])
const submitting = ref(false)

const form = ref({
  CourseName: '',
  TotalHours: 0,
  TotalPrice: 0,
  ChildUserIDs: [] as number[],
  Teacher: '',
  Location: '',
})

function toggleChild(id: number) {
  const i = form.value.ChildUserIDs.indexOf(id)
  if (i >= 0) form.value.ChildUserIDs.splice(i, 1)
  else form.value.ChildUserIDs.push(id)
}

async function loadChildUsers() {
  try {
    childUsers.value = await listUsers('child')
  } catch (e) {
    console.error(e)
  }
}

async function handleSubmit() {
  if (form.value.ChildUserIDs.length === 0) {
    toast.warning('请至少选择一个孩子')
    return
  }
  if (!form.value.CourseName.trim()) {
    toast.warning('请输入课程名称')
    return
  }
  if (form.value.TotalHours <= 0) {
    toast.warning('请输入有效的总课时')
    return
  }

  const pricePerHour =
    form.value.TotalHours > 0 ? form.value.TotalPrice / form.value.TotalHours : 0

  submitting.value = true
  try {
    await batchCreateCourse({
      ChildUserIDs: form.value.ChildUserIDs,
      CourseName: form.value.CourseName.trim(),
      TotalHours: form.value.TotalHours,
      TotalPrice: form.value.TotalPrice,
      PricePerHour: pricePerHour,
      Teacher: form.value.Teacher,
      Location: form.value.Location,
    })
    toast.success(`已为 ${form.value.ChildUserIDs.length} 个孩子创建课程`)
    router.push('/courses')
  } catch (e: any) {
    toast.error('创建失败：' + (e.message || '未知错误'))
  } finally {
    submitting.value = false
  }
}

onMounted(loadChildUsers)
</script>