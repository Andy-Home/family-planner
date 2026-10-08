<template>
    <Modal :model-value="modelValue" :title="editTarget ? '✏️ 编辑待办' : '➕ 新建待办'"
        @update:model-value="$emit('update:modelValue', $event)" @confirm="handleSave">
        <div class="space-y-4">
            <!-- 标题 -->
            <div>
                <label class="block text-sm font-medium text-gray-700 mb-1">
                    标题 <span class="text-red-500">*</span>
                </label>
                <input v-model="form.Title" type="text" placeholder="要做什么？"
                    class="w-full rounded-xl border-gray-200 focus:border-purple-400 focus:ring-2 focus:ring-purple-200 p-2.5 text-sm" />
            </div>

            <!-- 描述 -->
            <div>
                <label class="block text-sm font-medium text-gray-700 mb-1">描述</label>
                <textarea v-model="form.Description" rows="2" placeholder="补充说明（可选）"
                    class="w-full rounded-xl border-gray-200 focus:border-purple-400 focus:ring-2 focus:ring-purple-200 p-2.5 text-sm"></textarea>
            </div>

            <!-- 优先级（四象限） -->
            <div>
                <label class="block text-sm font-medium text-gray-700 mb-2">优先级</label>
                <div class="grid grid-cols-2 gap-2">
                    <button v-for="p in PRIORITIES" :key="p.value" type="button" @click="form.Priority = p.value"
                        :class="[
                            'flex items-center gap-2 p-2.5 rounded-xl border-2 transition text-left',
                            form.Priority === p.value
                                ? [p.borderClass, p.bgClass]
                                : 'border-gray-100 bg-white hover:border-gray-200',
                        ]">
                        <span class="w-3 h-3 rounded-full flex-shrink-0" :style="{ backgroundColor: p.color }"></span>
                        <div class="flex-1 min-w-0">
                            <div
                                :class="['text-xs font-medium', form.Priority === p.value ? p.textClass : 'text-gray-700']">
                                {{ p.name }}
                            </div>
                        </div>
                    </button>
                </div>
            </div>

            <!-- 分类 -->
            <div>
                <label class="block text-sm font-medium text-gray-700 mb-1">分类</label>
                <select v-model.number="form.CategoryID"
                    class="w-full rounded-xl border-gray-200 focus:border-purple-400 focus:ring-2 focus:ring-purple-200 p-2.5 text-sm">
                    <option :value="0">无分类</option>
                    <option v-for="c in categories" :key="c.ID" :value="c.ID">
                        {{ c.Icon }} {{ c.Name }}
                    </option>
                </select>
            </div>

            <!-- 标签 -->
            <div>
                <label class="block text-sm font-medium text-gray-700 mb-1">
                    标签
                    <span class="text-xs font-normal text-gray-400">（点击选择）</span>
                </label>
                <div v-if="tags.length === 0" class="text-xs text-gray-400 py-1">暂无标签，可在「标签管理」中创建</div>
                <div v-else class="flex flex-wrap gap-1.5">
                    <button v-for="tag in tags" :key="tag.ID" type="button" @click="toggleTag(tag.ID)" :class="[
                        'text-xs px-2.5 py-1 rounded-full border transition',
                        form.TagIDs.includes(tag.ID)
                            ? 'border-transparent text-white'
                            : 'border-gray-200 text-gray-600 hover:border-gray-300',
                    ]" :style="form.TagIDs.includes(tag.ID) ? { backgroundColor: tag.Color || '#636e72' } : {}">
                        #{{ tag.Name }}
                    </button>
                </div>
            </div>

            <!-- 截止日期 -->
            <div>
                <label class="block text-sm font-medium text-gray-700 mb-1">截止日期</label>
                <DatePicker v-model="form.DueDate" />
            </div>

            <!-- 承担人（孩子角色时隐藏，默认分配给自己） -->
            <div v-if="currentUserRole !== 'child'">
                <label class="block text-sm font-medium text-gray-700 mb-1">分配给</label>
                <select v-model.number="form.AssigneeID"
                    class="w-full rounded-xl border-gray-200 focus:border-purple-400 focus:ring-2 focus:ring-purple-200 p-2.5 text-sm">
                    <option v-for="u in assignableUsers" :key="u.ID" :value="u.ID">
                        {{ u.DisplayName }} {{ u.ID === currentUserId ? '（我自己）' : '' }}
                    </option>
                </select>
            </div>
            <!-- 重复设置（仅新建时显示） -->
            <div v-if="!editTarget">
                <label class="block text-sm font-medium text-gray-700 mb-1">重复</label>
                <select v-model="form.RepeatType"
                    class="w-full rounded-xl border-gray-200 focus:border-purple-400 focus:ring-2 focus:ring-purple-200 p-2.5 text-sm">
                    <option value="none">不重复</option>
                    <option v-for="r in REPEAT_TYPES" :key="r.value" :value="r.value">{{ r.label }}</option>
                </select>
                <div v-if="form.RepeatType === 'custom'" class="mt-2 flex items-center gap-2">
                    <span class="text-sm text-gray-500">每隔</span>
                    <input v-model.number="form.RepeatInterval" type="number" min="1"
                        class="w-20 rounded-xl border-gray-200 p-2 text-sm text-center" />
                    <span class="text-sm text-gray-500">天</span>
                </div>
            </div>

            <!-- 编辑已有实例时，如果是重复任务，显示提示 -->
            <div v-else-if="editTarget.TemplateID > 0" class="p-3 bg-purple-50 rounded-xl border border-purple-100">
                <div class="text-xs text-purple-700">
                    🔁 这是重复任务，重复规则由模板控制。
                </div>
            </div>

            <!-- 附件（仅编辑已有 TODO 时显示，因为新建时还没有 ID） -->
            <AttachmentPanel v-if="editTarget" :todo-id="editTarget.ID" :readonly="false" />
            <div v-else class="text-xs text-gray-400 p-2 bg-gray-50 rounded-lg">
                💡 附件功能在保存后可上传
            </div>

        </div>
    </Modal>
</template>

<script setup lang="ts">
import { ref, computed, watch } from 'vue'
import Modal from '@/components/Modal.vue'
import DatePicker from '@/components/DatePicker.vue'
import AttachmentPanel from './AttachmentPanel.vue'
import type { Todo, TodoCategory, TodoTag } from '@/api/todo'
import type { User } from '@/api/auth'
import { PRIORITIES, REPEAT_TYPES } from '@/utils/priority'
import { toast } from '@/composables/useToast'

const props = defineProps<{
    modelValue: boolean
    editTarget: Todo | null
    categories: TodoCategory[]
    tags: TodoTag[]
    familyUsers: User[]
    currentUserId: number
    currentUserRole: string
}>()

const emit = defineEmits<{
    (e: 'update:modelValue', value: boolean): void
    (e: 'save', data: any, isTemplate?: boolean): void
}>()

const form = ref({
    Title: '',
    Description: '',
    Priority: 1,
    CategoryID: 0,
    TagIDs: [] as number[],
    DueDate: '',
    AssigneeID: 0,
    RepeatType: 'none',
    RepeatInterval: 1,
})

// 可分配的人：孩子只能分配给自己，其他角色可以分配给全家
const assignableUsers = computed(() => {
    if (props.currentUserRole === 'child') {
        return props.familyUsers.filter(u => u.ID === props.currentUserId)
    }
    return props.familyUsers
})

watch(
    () => props.editTarget,
    (t) => {
        if (t) {
            form.value = {
                Title: t.Title,
                Description: t.Description || '',
                Priority: t.Priority,
                CategoryID: t.CategoryID || 0,
                TagIDs: (t.Tags || []).map(tag => tag.ID),
                DueDate: t.DueDate ? t.DueDate.slice(0, 10) : '',
                AssigneeID: t.AssigneeID,
                RepeatType: 'none', // 编辑模式下不用
                RepeatInterval: 1,
            }
        } else {
            form.value = {
                Title: '',
                Description: '',
                Priority: 1,
                CategoryID: 0,
                TagIDs: [],
                DueDate: '',
                AssigneeID: props.currentUserId,
                RepeatType: 'none',
                RepeatInterval: 1,
            }
        }
    },
    { immediate: true }
)

function toggleTag(id: number) {
    const idx = form.value.TagIDs.indexOf(id)
    if (idx >= 0) form.value.TagIDs.splice(idx, 1)
    else form.value.TagIDs.push(id)
}

function handleSave() {
    if (!form.value.Title.trim()) {
        toast.error('请输入标题')
        return
    }
    const baseData = {
        Title: form.value.Title.trim(),
        Description: form.value.Description.trim(),
        Priority: form.value.Priority,
        CategoryID: form.value.CategoryID,
        TagIDs: form.value.TagIDs,
        DueDate: form.value.DueDate ? new Date(form.value.DueDate + 'T12:00:00').toISOString() : null,
        AssigneeID: form.value.AssigneeID,
    }

    if (!props.editTarget && form.value.RepeatType !== 'none') {
        // 创建重复任务
        emit('save', {
            ...baseData,
            RepeatType: form.value.RepeatType,
            RepeatInterval: form.value.RepeatInterval,
            StartDate: baseData.DueDate,
        }, true) // true 表示是模板
    } else {
        emit('save', baseData, false)
    }
}
</script>