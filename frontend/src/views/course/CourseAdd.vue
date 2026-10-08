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

    <!-- 主卡片 -->
    <div class="bg-white rounded-2xl shadow-lg border border-gray-100 p-6">
      <h1 class="text-xl font-bold mb-6 flex items-center gap-2">
        <span class="text-2xl">➕</span> 添加课程
        <span class="text-sm font-normal text-gray-400 ml-1">— {{ appStore.currentChild?.DisplayName || '未选择孩子' }}</span>
      </h1>

      <!-- 没有孩子时的提示 -->
      <div v-if="!appStore.currentChild" class="mb-4 p-3 bg-yellow-50 border border-yellow-200 rounded-xl text-sm text-yellow-700">
        ⚠️ 还没有选择孩子，请先返回课时管理页面添加或选择孩子。
      </div>

      <form @submit.prevent="handleSubmit" class="space-y-4">
        <!-- 课程名称 -->
        <div class="flex items-center gap-4">
          <label class="w-24 sm:w-28 text-right text-sm font-medium text-gray-700 flex-shrink-0">
            课程名称 <span class="text-red-500">*</span>
          </label>
          <input
            v-model="form.CourseName"
            type="text"
            class="flex-1 rounded-xl border-gray-200 focus:border-purple-400 focus:ring-2 focus:ring-purple-200 transition p-2.5 text-sm"
            placeholder="例如：数学思维、钢琴"
            required
          />
        </div>

        <!-- 总课时 -->
        <div class="flex items-center gap-4">
          <label class="w-24 sm:w-28 text-right text-sm font-medium text-gray-700 flex-shrink-0">
            总课时 <span class="text-red-500">*</span>
          </label>
          <input
            v-model.number="form.TotalHours"
            type="number"
            step="0.5"
            min="0.5"
            class="flex-1 rounded-xl border-gray-200 focus:border-purple-400 focus:ring-2 focus:ring-purple-200 transition p-2.5 text-sm"
            placeholder="请输入总课时"
            required
          />
        </div>

        <!-- 总价 -->
        <div class="flex items-center gap-4">
          <label class="w-24 sm:w-28 text-right text-sm font-medium text-gray-700 flex-shrink-0">
            总价 (¥) <span class="text-red-500">*</span>
          </label>
          <input
            v-model.number="totalPrice"
            type="number"
            step="0.01"
            min="0.01"
            class="flex-1 rounded-xl border-gray-200 focus:border-purple-400 focus:ring-2 focus:ring-purple-200 transition p-2.5 text-sm"
            placeholder="请输入总价"
            required
          />
        </div>

        <!-- 自动计算单价 -->
        <div v-if="form.TotalHours && totalPrice" class="flex items-center gap-4">
          <div class="w-24 sm:w-28 flex-shrink-0"></div>
          <div class="flex-1 text-sm text-gray-500 bg-gray-50 p-2.5 rounded-xl">
            单价：<span class="font-semibold text-purple-600">¥{{ (totalPrice / form.TotalHours).toFixed(2) }}</span> / 节
          </div>
        </div>

        <!-- 老师 / 机构 -->
        <div class="flex items-center gap-4">
          <label class="w-24 sm:w-28 text-right text-sm font-medium text-gray-700 flex-shrink-0">
            老师 / 机构
          </label>
          <input
            v-model="form.Teacher"
            type="text"
            class="flex-1 rounded-xl border-gray-200 focus:border-purple-400 focus:ring-2 focus:ring-purple-200 transition p-2.5 text-sm"
            placeholder="例如：王老师、新东方"
          />
        </div>

        <!-- 上课地点 -->
        <div class="flex items-center gap-4">
          <label class="w-24 sm:w-28 text-right text-sm font-medium text-gray-700 flex-shrink-0">
            上课地点
          </label>
          <input
            v-model="form.Location"
            type="text"
            class="flex-1 rounded-xl border-gray-200 focus:border-purple-400 focus:ring-2 focus:ring-purple-200 transition p-2.5 text-sm"
            placeholder="例如：向光跑、线上"
          />
        </div>

        <!-- 提交按钮 -->
        <div class="flex items-center gap-4 pt-2">
          <div class="w-24 sm:w-28 flex-shrink-0"></div>
          <button
            type="submit"
            class="flex-1 py-2.5 px-4 rounded-xl font-medium transition flex items-center justify-center gap-2 bg-purple-600 text-white hover:bg-purple-700 shadow-md disabled:opacity-50 disabled:cursor-not-allowed"
            :disabled="isSubmitting || !appStore.currentChild"
          >
            <span v-if="isSubmitting">提交中...</span>
            <span v-else>创建课程</span>
          </button>
        </div>
      </form>
    </div>
  </div>
</template>

<script setup lang="ts">
import { reactive, ref, onMounted, computed } from 'vue'
import { useRouter } from 'vue-router'
import { useAppStore } from '@/stores/app'
import { createCourse } from '@/api/course'
import { toast } from '@/composables/useToast'

const router = useRouter()
const appStore = useAppStore()
const totalPrice = ref(0)
const isSubmitting = ref(false)
const childUserID = computed(() => appStore.currentChild?.ID || 0)

const form = reactive({
  ChildUserID: 0,
  CourseName: '',
  TotalHours: 0,
  PricePerHour: 0,
  TotalPrice: 0,
  Teacher: '',
  Location: '',
})

// 初始化时从全局状态取当前孩子
onMounted(async () => {
  await appStore.loadChildUsers()
})

const handleSubmit = async () => {
  // 校验
  if (!appStore.currentChild) {
    toast.error('请先选择孩子')
    return
  }
  if (!form.CourseName?.trim()) {
    toast.error('请输入课程名称')
    return
  }
  if (!form.TotalHours || form.TotalHours <= 0) {
    toast.error('请输入有效的总课时')
    return
  }
  if (!totalPrice.value || totalPrice.value <= 0) {
    toast.error('请输入有效的总价')
    return
  }

  // 确保 ChildName 是最新的当前孩子
  form.ChildUserID = childUserID.value

  // 计算单价并保存总价
  form.PricePerHour = totalPrice.value / form.TotalHours
  form.TotalPrice = totalPrice.value

  isSubmitting.value = true
  try {
    await createCourse(form)
    // 成功后跳转到课时管理页
    router.push('/courses')
  } catch (error: any) {
    toast.error('创建失败：' + (error.message || '未知错误'))
  } finally {
    isSubmitting.value = false
  }
}
</script>