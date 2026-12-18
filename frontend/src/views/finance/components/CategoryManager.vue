<template>
  <Modal v-model="visible" title="⚙️ 分类管理" @confirm="$emit('update:modelValue', false)">
    <div class="space-y-4 min-h-[300px] lg:min-h-[400px]">
      <!-- Tab 切换 -->
      <div class="flex gap-2 border-b border-gray-100 pb-2 flex-wrap">
        <button
          :class="[
            'px-3 lg:px-4 py-1.5 text-sm font-medium rounded-lg transition',
            tab === 'expense' ? 'bg-red-50 text-red-600' : 'text-gray-500 hover:bg-gray-50',
          ]"
          @click="tab = 'expense'"
        >
          支出分类
        </button>
        <button
          :class="[
            'px-3 lg:px-4 py-1.5 text-sm font-medium rounded-lg transition',
            tab === 'income' ? 'bg-green-50 text-green-600' : 'text-gray-500 hover:bg-gray-50',
          ]"
          @click="tab = 'income'"
        >
          收入分类
        </button>
        <button
          class="ml-auto text-sm text-purple-600 hover:text-purple-700 font-medium"
          @click="openEdit()"
        >
          ➕ 新增分类
        </button>
      </div>

      <!-- 列表 -->
      <div class="space-y-1 max-h-64 lg:max-h-80 overflow-y-auto pr-2">
        <div
          v-for="cat in currentCategories"
          :key="cat.ID"
          class="flex items-center justify-between p-2.5 rounded-lg hover:bg-gray-50 border border-transparent group"
        >
          <div class="flex items-center gap-2 min-w-0">
            <span class="text-sm text-gray-800 truncate">
              {{ cat.Icon || '📁' }} {{ cat.Name }}
            </span>
            <span
              v-if="cat.ExpenseGroup"
              class="text-[10px] px-1.5 py-0.5 rounded bg-gray-100 text-gray-500 flex-shrink-0"
            >
              {{ cat.ExpenseGroup === 'fixed' ? '固定' : '动态' }}
            </span>
          </div>
          <div
            class="flex gap-2 opacity-100 lg:opacity-0 lg:group-hover:opacity-100 transition flex-shrink-0"
          >
            <button class="text-xs text-purple-600 hover:text-purple-800" @click="openEdit(cat)">
              编辑
            </button>
            <button class="text-xs text-red-500 hover:text-red-700" @click="handleDelete(cat)">
              删除
            </button>
          </div>
        </div>
        <div v-if="currentCategories.length === 0" class="text-center text-gray-400 text-sm py-8">
          暂无分类
        </div>
      </div>
    </div>

    <!-- 内部编辑弹窗 -->
    <Modal
      v-model="showEditModal"
      :title="editForm.ID ? '编辑分类' : '新建分类'"
      @confirm="handleSave"
    >
      <div class="space-y-4">
        <div>
          <label class="block text-sm font-medium text-gray-700 mb-1">图标 (Emoji)</label>
          <input
            v-model="editForm.Icon"
            type="text"
            class="w-full rounded-xl border-gray-200 p-2.5 text-sm"
            placeholder="如：🍔"
            maxlength="2"
          />
        </div>
        <div>
          <label class="block text-sm font-medium text-gray-700 mb-1">分类名称</label>
          <input
            v-model="editForm.Name"
            type="text"
            class="w-full rounded-xl border-gray-200 p-2.5 text-sm"
            placeholder="如：餐饮、工资"
          />
        </div>
        <div v-if="tab === 'expense'">
          <label class="block text-sm font-medium text-gray-700 mb-1">支出类型</label>
          <select
            v-model="editForm.ExpenseGroup"
            class="w-full rounded-xl border-gray-200 p-2.5 text-sm"
          >
            <option value="dynamic">动态支出 (如餐饮、交通)</option>
            <option value="fixed">固定支出 (如房贷、水电)</option>
          </select>
        </div>
      </div>
    </Modal>
  </Modal>
</template>

<script setup lang="ts">
import { ref, computed, watch } from 'vue'
import Modal from '@/components/ui/Modal.vue'
import {
  listCategories,
  createCategory,
  deleteCategory,
  updateCategory,
  type Category,
} from '@/api/finance'
import { toast } from '@/composables/useToast'

const props = defineProps<{ modelValue: boolean }>()
const emit = defineEmits<{ (e: 'update:modelValue', v: boolean): void; (e: 'success'): void }>()

const visible = ref(props.modelValue)
watch(
  () => props.modelValue,
  (v) => {
    visible.value = v
  },
)

watch(visible, (v) => {
  emit('update:modelValue', v)
})

const tab = ref<'expense' | 'income'>('expense')
const categories = ref<Category[]>([])
const currentCategories = computed(() => categories.value.filter((c) => c.Type === tab.value))

const showEditModal = ref(false)
const editForm = ref<any>({ ID: 0, Name: '', ExpenseGroup: 'dynamic' })

const loadCategories = async () => {
  categories.value = await listCategories()
}

const openEdit = (cat?: Category) => {
  editForm.value = cat ? { ...cat } : { ID: 0, Name: '', ExpenseGroup: 'dynamic' }
  showEditModal.value = true
}

const handleSave = async () => {
  if (!editForm.value.Name.trim()) return toast.warning('请输入名称')
  try {
    if (editForm.value.ID) {
      await updateCategory(editForm.value.ID, {
        Name: editForm.value.Name,
        ExpenseGroup: editForm.value.ExpenseGroup,
        Icon: editForm.value.Icon,
      })
      toast.success('更新成功')
    } else {
      await createCategory({
        Name: editForm.value.Name,
        Type: tab.value,
        ExpenseGroup: tab.value === 'expense' ? editForm.value.ExpenseGroup : '',
        Icon: editForm.value.Icon,
      })
      toast.success('创建成功')
    }
    showEditModal.value = false
    await loadCategories()
  } catch (e: any) {
    toast.error(e.message)
  }
}

const handleDelete = async (cat: Category) => {
  if (!confirm(`确定删除分类「${cat.Name}」吗？`)) return
  try {
    await deleteCategory(cat.ID)
    toast.success('已删除')
    loadCategories()
  } catch (e: any) {
    toast.error(e.message)
  }
}

watch(visible, (v) => {
  if (v) loadCategories()
})
</script>
