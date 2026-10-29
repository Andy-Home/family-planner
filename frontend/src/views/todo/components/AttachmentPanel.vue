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
        :disabled="uploading"
        class="text-xs px-2.5 py-1 rounded-lg bg-purple-50 text-purple-600 hover:bg-purple-100 transition disabled:opacity-50"
        @click="triggerFileInput"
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
    >

    <!-- 空 -->
    <div
      v-if="attachments.length === 0"
      class="text-xs text-gray-400 py-1"
    >
      暂无附件
    </div>

    <template v-else>
      <!-- 图片网格：完整展示，不裁剪 -->
      <div
        v-if="imageAttachments.length > 0"
        class="space-y-3 mb-3"
      >
        <div
          v-for="att in imageAttachments"
          :key="att.ID"
          class="group relative rounded-xl overflow-hidden border border-gray-100 bg-gray-50"
        >
          <!-- 图片：宽度撑满，高度按比例自适应 -->
          <img
            v-if="previewCache[att.ID]"
            :src="previewCache[att.ID]"
            class="w-full h-auto max-h-[500px] object-contain cursor-pointer block"
            :alt="att.FileName"
            @click="previewImage(att)"
          >
          <div
            v-else
            class="w-full h-48 flex items-center justify-center text-gray-300 text-3xl"
          >
            🖼️
          </div>

          <!-- 悬停操作：绝对定位在右上角 -->
          <div
            class="absolute top-2 right-2 flex items-center gap-1 opacity-0 group-hover:opacity-100 transition"
          >
            <button
              type="button"
              class="w-8 h-8 rounded-full bg-white/90 hover:bg-white shadow-md flex items-center justify-center text-sm"
              title="查看大图"
              @click.stop="previewImage(att)"
            >
              🔍
            </button>
            <button
              type="button"
              class="w-8 h-8 rounded-full bg-white/90 hover:bg-white shadow-md flex items-center justify-center text-sm"
              title="下载"
              @click.stop="download(att)"
            >
              ⬇️
            </button>
            <button
              v-if="!readonly"
              type="button"
              class="w-8 h-8 rounded-full bg-red-500/90 hover:bg-red-500 shadow-md flex items-center justify-center text-sm text-white"
              title="删除"
              @click.stop="remove(att)"
            >
              🗑️
            </button>
          </div>

          <!-- 文件名 -->
          <div
            class="absolute bottom-0 left-0 right-0 bg-gradient-to-t from-black/70 to-transparent px-3 py-2"
          >
            <div class="text-xs text-white truncate">
              {{ att.FileName }}
            </div>
          </div>
        </div>
      </div>

      <!-- 非图片文件列表 -->
      <div
        v-if="nonImageAttachments.length > 0"
        class="space-y-1.5"
      >
        <div
          v-for="att in nonImageAttachments"
          :key="att.ID"
          class="flex items-center gap-2 p-2 bg-gray-50 rounded-lg hover:bg-gray-100 transition"
        >
          <div
            class="w-10 h-10 rounded bg-red-50 text-red-500 flex items-center justify-center text-lg flex-shrink-0"
          >
            📄
          </div>
          <div class="flex-1 min-w-0">
            <div class="text-sm text-gray-800 truncate">
              {{ att.FileName }}
            </div>
            <div class="text-xs text-gray-400">
              {{ formatSize(att.FileSize) }}
            </div>
          </div>
          <button
            type="button"
            class="text-xs text-purple-600 hover:text-purple-800 transition px-1.5 py-0.5"
            title="下载"
            @click="download(att)"
          >
            ⬇️
          </button>
          <button
            v-if="!readonly"
            type="button"
            class="text-xs text-red-500 hover:text-red-700 transition px-1.5 py-0.5"
            title="删除"
            @click="remove(att)"
          >
            🗑️
          </button>
        </div>
      </div>
    </template>

    <!-- 大图预览层 -->
    <Teleport to="body">
      <Transition
        enter-active-class="transition duration-150 ease-out"
        enter-from-class="opacity-0"
        enter-to-class="opacity-100"
        leave-active-class="transition duration-100 ease-in"
        leave-from-class="opacity-100"
        leave-to-class="opacity-0"
      >
        <div
          v-if="previewUrl"
          class="fixed inset-0 z-[200] bg-black/90 flex items-center justify-center p-4"
          @click="previewUrl = ''"
        >
          <img
            :src="previewUrl"
            class="max-w-full max-h-full rounded-lg shadow-2xl"
            alt="预览"
          >
          <button
            class="absolute top-4 right-4 text-white text-3xl hover:opacity-70 transition"
            @click="previewUrl = ''"
          >
            ✕
          </button>
          <button
            class="absolute bottom-6 left-1/2 -translate-x-1/2 text-white text-sm bg-white/10 hover:bg-white/20 px-4 py-2 rounded-full transition"
            @click.stop="previewUrl = ''"
          >
            点击任意处关闭
          </button>
        </div>
      </Transition>
    </Teleport>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted, watch } from 'vue'
import {
  listAttachments,
  uploadAttachment,
  deleteAttachment,
  downloadAttachment,
  type TodoAttachment,
} from '@/api/todo'

const props = defineProps<{
  todoId: number | null
  readonly?: boolean
}>()

const attachments = ref<TodoAttachment[]>([])
const uploading = ref(false)
const fileInputRef = ref<HTMLInputElement>()
const previewUrl = ref('')
const previewCache = ref<Record<number, string>>({})

// 拆分图片 / 非图片
const imageAttachments = computed(() => attachments.value.filter((a) => isImage(a.MimeType)))
const nonImageAttachments = computed(() => attachments.value.filter((a) => !isImage(a.MimeType)))

function isImage(mime: string) {
  return mime?.startsWith('image/') || false
}

// 加载图片缩略图（带鉴权）
async function loadImagePreview(att: TodoAttachment) {
  if (!isImage(att.MimeType) || previewCache.value[att.ID]) return
  try {
    const token = localStorage.getItem('family_token')
    const res = await fetch(`/api/v1/attachments/${att.ID}/download`, {
      headers: token ? { Authorization: `Bearer ${token}` } : {},
    })
    if (!res.ok) return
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
    // 加载所有图片预览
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
    alert('上传失败：' + (error.message || '未知错误'))
  } finally {
    uploading.value = false
  }
}

async function remove(att: TodoAttachment) {
  if (!props.todoId) return
  if (!confirm(`确定删除附件「${att.FileName}」吗？`)) return
  try {
    await deleteAttachment(props.todoId, att.ID)
    if (previewCache.value[att.ID]) {
      URL.revokeObjectURL(previewCache.value[att.ID])
      delete previewCache.value[att.ID]
    }
    await load()
  } catch (error: any) {
    alert('删除失败：' + (error.message || '未知错误'))
  }
}

async function download(att: TodoAttachment) {
  try {
    await downloadAttachment(att.ID, att.FileName)
  } catch (error: any) {
    alert('下载失败：' + (error.message || '未知错误'))
  }
}

function formatSize(size: number) {
  if (size < 1024) return `${size} B`
  if (size < 1024 * 1024) return `${(size / 1024).toFixed(1)} KB`
  return `${(size / 1024 / 1024).toFixed(1)} MB`
}

// 卸载时清理 Blob URL
function cleanup() {
  for (const url of Object.values(previewCache.value)) {
    URL.revokeObjectURL(url)
  }
  previewCache.value = {}
}

watch(() => props.todoId, load)
onMounted(load)

// 组件卸载时清理
import { onUnmounted } from 'vue'
onUnmounted(cleanup)
</script>
