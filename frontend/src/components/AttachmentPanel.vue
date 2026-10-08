<template>
  <div class="border-t border-gray-100 pt-3 mt-3">
    <div class="flex items-center justify-between mb-2">
      <label class="text-sm font-medium text-gray-700">
        📎 附件
        <span class="text-xs font-normal text-gray-400">（最多 5 个，每个 ≤ 10MB）</span>
      </label>
      <button
        v-if="!readonly && attachments.length < 5"
        type="button"
        @click="triggerFileInput"
        :disabled="uploading"
        class="text-xs px-2.5 py-1 rounded-lg bg-purple-50 text-purple-600 hover:bg-purple-100 transition disabled:opacity-50"
      >
        <span v-if="uploading">上传中...</span>
        <span v-else>+ 上传</span>
      </button>
    </div>

    <input
      ref="fileInputRef"
      type="file"
      class="hidden"
      accept="image/jpeg,image/png,image/gif,image/webp,application/pdf"
      @change="handleFileChange"
    />

    <div v-if="attachments.length === 0" class="text-xs text-gray-400 py-1">
      暂无附件
    </div>
    <div v-else class="space-y-1.5">
      <div
        v-for="att in attachments"
        :key="att.ID"
        class="flex items-center gap-2 p-2 bg-gray-50 rounded-lg hover:bg-gray-100 transition group"
      >
        <!-- 图片预览缩略图 -->
        <img
          v-if="isImage(att.MimeType)"
          :src="getImageSrc(att.ID)"
          class="w-10 h-10 rounded object-cover flex-shrink-0 cursor-pointer"
          @click="previewImage(att)"
          alt=""
        />
        <div
          v-else
          class="w-10 h-10 rounded bg-red-50 text-red-500 flex items-center justify-center text-lg flex-shrink-0"
        >
          📄
        </div>

        <div class="flex-1 min-w-0">
          <div class="text-sm text-gray-800 truncate">{{ att.FileName }}</div>
          <div class="text-xs text-gray-400">{{ formatSize(att.FileSize) }}</div>
        </div>

        <button
          type="button"
          @click="download(att)"
          class="text-xs text-purple-600 hover:text-purple-800 transition"
          title="下载"
        >
          ⬇️
        </button>
        <button
          v-if="!readonly"
          type="button"
          @click="remove(att)"
          class="text-xs text-red-500 hover:text-red-700 transition"
          title="删除"
        >
          🗑️
        </button>
      </div>
    </div>

    <!-- 图片预览弹层 -->
    <div
      v-if="previewUrl"
      class="fixed inset-0 z-[100] bg-black/80 flex items-center justify-center p-4"
      @click="previewUrl = ''"
    >
      <img :src="previewUrl" class="max-w-full max-h-full rounded-lg" alt="" />
      <button
        class="absolute top-4 right-4 text-white text-2xl hover:opacity-70"
        @click="previewUrl = ''"
      >
        ✕
      </button>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted, watch } from 'vue'
import {
  listAttachments,
  uploadAttachment,
  deleteAttachment,
  downloadAttachment,
  type TodoAttachment,
} from '@/api/todo'
import { toast } from '@/composables/useToast'

const props = defineProps<{
  todoId: number | null
  readonly?: boolean
}>()

const attachments = ref<TodoAttachment[]>([])
const uploading = ref(false)
const fileInputRef = ref<HTMLInputElement>()
const previewUrl = ref('')

function isImage(mime: string) {
  return mime.startsWith('image/')
}

function getImageSrc(id: number) {
  // 用 fetch 加载太麻烦，这里直接构造 URL（如果后端未鉴权图片可匿名访问）
  // 由于我们的下载接口需要 token，这里预览改用 Blob 加载
  return `${previewCache.value[id] || ''}`
}

// 图片预览的 Blob URL 缓存
const previewCache = ref<Record<number, string>>({})

async function loadImagePreview(att: TodoAttachment) {
  if (!isImage(att.MimeType) || previewCache.value[att.ID]) return
  try {
    const token = localStorage.getItem('family_token')
    const res = await fetch(`/api/v1/attachments/${att.ID}/download`, {
      headers: token ? { Authorization: `Bearer ${token}` } : {},
    })
    const blob = await res.blob()
    previewCache.value[att.ID] = URL.createObjectURL(blob)
  } catch (e) {
    console.warn('加载图片预览失败', e)
  }
}

function previewImage(att: TodoAttachment) {
  previewUrl.value = previewCache.value[att.ID] || ''
}

async function load() {
  if (!props.todoId) {
    attachments.value = []
    return
  }
  try {
    attachments.value = await listAttachments(props.todoId)
    // 加载图片预览
    for (const att of attachments.value) {
      if (isImage(att.MimeType)) await loadImagePreview(att)
    }
  } catch (e) {
    console.warn('加载附件失败', e)
    attachments.value = []
  }
}

function triggerFileInput() {
  fileInputRef.value?.click()
}

async function handleFileChange(e: Event) {
  const target = e.target as HTMLInputElement
  const file = target.files?.[0]
  if (!file || !props.todoId) return

  uploading.value = true
  try {
    await uploadAttachment(props.todoId, file)
    target.value = ''
    await load()
  } catch (error: any) {
    toast.error('上传失败：' + (error.message || '未知错误'))
  } finally {
    uploading.value = false
  }
}

async function remove(att: TodoAttachment) {
  if (!props.todoId) return
  if (!confirm(`确定删除附件「${att.FileName}」吗？`)) return
  try {
    await deleteAttachment(props.todoId, att.ID)
    // 清理缓存
    if (previewCache.value[att.ID]) {
      URL.revokeObjectURL(previewCache.value[att.ID])
      delete previewCache.value[att.ID]
    }
    await load()
  } catch (error: any) {
    toast.error('删除失败：' + (error.message || '未知错误'))
  }
}

async function download(att: TodoAttachment) {
  try {
    await downloadAttachment(att.ID, att.FileName)
  } catch (error: any) {
    toast.error('下载失败：' + (error.message || '未知错误'))
  }
}

function formatSize(size: number) {
  if (size < 1024) return `${size} B`
  if (size < 1024 * 1024) return `${(size / 1024).toFixed(1)} KB`
  return `${(size / 1024 / 1024).toFixed(1)} MB`
}

watch(() => props.todoId, load)
onMounted(load)
</script>