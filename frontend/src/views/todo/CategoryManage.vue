<template>
    <div class="w-full max-w-3xl mx-auto space-y-4">
        <div class="flex items-center gap-2 text-sm text-gray-500">
            <router-link to="/" class="hover:text-purple-600">🏠 首页</router-link>
            <span>/</span>
            <router-link to="/todos" class="hover:text-purple-600">📝 待办事项</router-link>
            <span>/</span>
            <span class="text-gray-700 font-medium">📚 分类管理</span>
        </div>

        <div class="bg-white rounded-2xl shadow-sm border border-gray-100 p-6">
            <div class="flex items-center justify-between mb-4">
                <h2 class="text-xl font-bold">待办分类</h2>
                <button @click="openCreate"
                    class="px-4 py-2 rounded-xl bg-purple-600 text-white text-sm font-medium hover:bg-purple-700 shadow-md">
                    ➕ 新建分类
                </button>
            </div>

            <div v-if="categories.length === 0" class="text-center py-8 text-gray-400">暂无分类</div>
            <div v-else class="space-y-2">
                <div v-for="c in categories" :key="c.ID"
                    class="flex items-center gap-3 p-3 border border-gray-100 rounded-xl hover:bg-purple-50/30 transition">
                    <div class="w-10 h-10 rounded-full flex items-center justify-center text-lg flex-shrink-0"
                        :style="{ backgroundColor: (c.Color || '#7c3aed') + '20', color: c.Color || '#7c3aed' }">
                        {{ c.Icon || '📌' }}
                    </div>
                    <div class="flex-1">
                        <div class="flex items-center gap-2">
                            <span class="font-medium text-gray-800">{{ c.Name }}</span>
                            <span v-if="c.IsDefault"
                                class="text-xs px-1.5 py-0.5 rounded bg-purple-100 text-purple-600 font-medium">
                                默认
                            </span>
                        </div>
                        <div class="text-xs text-gray-400">排序：{{ c.SortOrder }}</div>
                    </div>
                    <button @click="openEdit(c)"
                        class="px-3 py-1.5 rounded-lg text-xs font-medium text-purple-600 bg-purple-50 hover:bg-purple-100 transition">
                        ✏️ 编辑
                    </button>
                    <button v-if="!c.IsDefault" @click="handleDelete(c)"
                        class="px-3 py-1.5 rounded-lg text-xs font-medium text-red-600 bg-red-50 hover:bg-red-100 transition">
                        🗑️
                    </button>
                    <span v-else
                        class="px-3 py-1.5 rounded-lg text-xs font-medium text-gray-300 bg-gray-50 cursor-not-allowed"
                        title="默认分类不能删除">
                        🗑️
                    </span>
                </div>
            </div>
        </div>

        <!-- 弹窗 -->
        <Modal v-model="showModal" :title="editTarget ? '编辑分类' : '新建分类'" @confirm="handleSave">
            <div class="space-y-3">
                <div>
                    <label class="block text-sm font-medium text-gray-700 mb-1">名称</label>
                    <input v-model="form.Name" type="text" placeholder="如：作业、家务、运动"
                        class="w-full rounded-xl border-gray-200 p-2.5 text-sm focus:border-purple-400 focus:ring-2 focus:ring-purple-200" />
                </div>
                <div class="grid grid-cols-2 gap-3">
                    <div>
                        <label class="block text-sm font-medium text-gray-700 mb-1">图标（emoji）</label>
                        <input v-model="form.Icon" type="text" placeholder="📚"
                            class="w-full rounded-xl border-gray-200 p-2.5 text-sm text-center" />
                    </div>
                    <div>
                        <label class="block text-sm font-medium text-gray-700 mb-1">颜色</label>
                        <input v-model="form.Color" type="color"
                            class="w-full h-[42px] rounded-xl border-gray-200 p-1 cursor-pointer" />
                    </div>
                </div>
                <div>
                    <label class="block text-sm font-medium text-gray-700 mb-1">排序（小的在前）</label>
                    <input v-model.number="form.SortOrder" type="number"
                        class="w-full rounded-xl border-gray-200 p-2.5 text-sm" />
                </div>
            </div>
        </Modal>
    </div>
</template>

<script setup lang="ts">
import { ref, reactive, onMounted } from 'vue'
import Modal from '@/components/ui/Modal.vue'
import { listCategories, createCategory, updateCategory, deleteCategory, type TodoCategory } from '@/api/todo'
import { toast } from '@/composables/useToast'

const categories = ref<TodoCategory[]>([])
const showModal = ref(false)
const editTarget = ref<TodoCategory | null>(null)

const form = reactive({
    Name: '',
    Icon: '📌',
    Color: '#7c3aed',
    SortOrder: 0,
})

async function load() {
    categories.value = await listCategories()
}

function openCreate() {
    editTarget.value = null
    form.Name = ''
    form.Icon = '📌'
    form.Color = '#7c3aed'
    form.SortOrder = categories.value.length
    showModal.value = true
}

function openEdit(c: TodoCategory) {
    editTarget.value = c
    form.Name = c.Name
    form.Icon = c.Icon || '📌'
    form.Color = c.Color || '#7c3aed'
    form.SortOrder = c.SortOrder
    showModal.value = true
}

async function handleSave() {
    if (!form.Name.trim()) {
        toast.error('请输入名称')
        return
    }
    try {
        if (editTarget.value) {
            await updateCategory(editTarget.value.ID, { ...form })
        } else {
            await createCategory({ ...form })
        }
        showModal.value = false
        await load()
    } catch (e: any) {
        toast.error('保存失败：' + (e.message || '未知错误'))
    }
}

async function handleDelete(c: TodoCategory) {
    if (!confirm(`确定删除分类「${c.Name}」吗？\n使用该分类的待办将变为未分类。`)) return
    try {
        await deleteCategory(c.ID)
        await load()
    } catch (e: any) {
        toast.error('删除失败：' + (e.message || '未知错误'))
    }
}

onMounted(load)
</script>