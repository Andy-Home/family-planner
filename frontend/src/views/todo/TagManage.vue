<template>
  <div class="w-full max-w-3xl mx-auto space-y-4">
    <div class="flex items-center gap-2 text-sm text-gray-500">
      <router-link
        to="/"
        class="hover:text-purple-600"
      >
        🏠 首页
      </router-link>
      <span>/</span>
      <span class="text-gray-700 font-medium">🏷️ 标签管理</span>
    </div>

    <div class="bg-white rounded-2xl shadow-sm border border-gray-100 p-6">
      <div class="flex items-center justify-between mb-4">
        <h2 class="text-xl font-bold">
          待办标签
        </h2>
        <button
          class="px-4 py-2 rounded-xl bg-purple-600 text-white text-sm font-medium hover:bg-purple-700 shadow-md"
          @click="openCreate"
        >
          ➕ 新建标签
        </button>
      </div>

      <div
        v-if="tags.length === 0"
        class="text-center py-8 text-gray-400"
      >
        暂无标签
      </div>
      <div
        v-else
        class="flex flex-wrap gap-2"
      >
        <div
          v-for="tag in tags"
          :key="tag.ID"
          class="group flex items-center gap-2 px-3 py-1.5 rounded-full border transition"
          :style="{
            borderColor: (tag.Color || '#636e72') + '40',
            backgroundColor: (tag.Color || '#636e72') + '10',
          }"
        >
          <span
            class="text-sm font-medium"
            :style="{ color: tag.Color || '#636e72' }"
          >
            #{{ tag.Name }}
          </span>
          <button
            class="text-xs text-gray-400 hover:text-purple-600 transition opacity-0 group-hover:opacity-100"
            title="编辑"
            @click="openEdit(tag)"
          >
            ✏️
          </button>
          <button
            class="text-xs text-gray-400 hover:text-red-500 transition opacity-0 group-hover:opacity-100"
            title="删除"
            @click="handleDelete(tag)"
          >
            ✕
          </button>
        </div>
      </div>
    </div>

    <!-- 新建/编辑弹窗 -->
    <Modal
      v-model="showModal"
      :title="editingTag ? '编辑标签' : '新建标签'"
      @confirm="handleSave"
    >
      <div class="space-y-3">
        <div>
          <label class="block text-sm font-medium text-gray-700 mb-1">名称</label>
          <input
            v-model="form.Name"
            type="text"
            placeholder="如：本周、紧急、长期"
            class="w-full rounded-xl border-gray-200 p-2.5 text-sm focus:border-purple-400 focus:ring-2 focus:ring-purple-200"
          >
        </div>
        <div>
          <label class="block text-sm font-medium text-gray-700 mb-1">颜色</label>
          <input
            v-model="form.Color"
            type="color"
            class="w-full h-[42px] rounded-xl border-gray-200 p-1 cursor-pointer"
          >
        </div>
      </div>
    </Modal>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, onMounted } from 'vue'
import Modal from '@/components/ui/Modal.vue'
import { listTags, createTag, updateTag, deleteTag, type TodoTag } from '@/api/todo'
import { toast } from '@/composables/useToast'

const tags = ref<TodoTag[]>([])
const showModal = ref(false)
const editingTag = ref<TodoTag | null>(null)

const form = reactive({
  Name: '',
  Color: '#636e72',
})

async function load() {
  tags.value = await listTags()
}

function openCreate() {
  editingTag.value = null
  form.Name = ''
  form.Color = '#636e72'
  showModal.value = true
}

function openEdit(tag: TodoTag) {
  editingTag.value = tag
  form.Name = tag.Name
  form.Color = tag.Color || '#636e72'
  showModal.value = true
}

async function handleSave() {
  if (!form.Name.trim()) {
    toast.warning('请输入名称')
    return
  }
  try {
    if (editingTag.value) {
      await updateTag(editingTag.value.ID, {
        Name: form.Name.trim(),
        Color: form.Color,
      })
      toast.success('已保存')
    } else {
      await createTag({ Name: form.Name.trim(), Color: form.Color })
      toast.success('已创建')
    }
    showModal.value = false
    await load()
  } catch (e: any) {
    toast.error('保存失败：' + (e.message || '未知错误'))
  }
}

async function handleDelete(tag: TodoTag) {
  if (!confirm(`确定删除标签「${tag.Name}」吗？`)) return
  try {
    await deleteTag(tag.ID)
    await load()
    toast.success('已删除')
  } catch (e: any) {
    toast.error('删除失败：' + (e.message || '未知错误'))
  }
}

onMounted(load)
</script>
