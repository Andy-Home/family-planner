<template>
  <Modal v-model="visible" title="检测到计划差异" @confirm="handleConfirm">
    <div class="space-y-4">
      <p class="text-sm text-gray-600">
        本次执行的组数/次数与计划基线不一致，是否将本次数据更新到计划中？
      </p>

      <div class="bg-gray-50 rounded-xl p-3 space-y-2 max-h-60 overflow-y-auto">
        <div
          v-for="diff in diffs"
          :key="diff.PlanItemID"
          class="flex items-center justify-between text-sm border-b border-gray-200 last:border-0 pb-2 last:pb-0"
        >
          <div
            class="flex items-center justify-between text-sm border-b border-gray-200 last:border-0 pb-2 last:pb-0"
          >
            <div class="font-medium text-gray-800">
              {{ diff.ExerciseName }}
              <span class="text-xs text-gray-400">（{{ diff.Level }}级）</span>
            </div>
            <div class="flex items-center gap-2 text-xs">
              <!-- 旧值 -->
              <span class="text-gray-500 line-through"
                >{{ diff.OldSets }}组×{{ diff.OldReps }}</span
              >
              <span class="text-gray-400">→</span>
              <!-- 新值：标绿显示变大，标红显示变小 -->
              <span
                :class="[
                  'font-bold',
                  diff.NewSets > diff.OldSets || diff.NewReps > diff.OldReps
                    ? 'text-green-600'
                    : 'text-red-600',
                ]"
              >
                {{ diff.NewSets }}组×{{ diff.NewReps }}
              </span>
            </div>
          </div>
        </div>
      </div>

      <div class="flex items-center justify-between pt-2">
        <label class="flex items-center gap-2 cursor-pointer">
          <input
            v-model="selectAll"
            type="checkbox"
            class="rounded text-purple-600"
            @change="toggleAll"
          />
          <span class="text-sm text-gray-700">全选更新</span>
        </label>
      </div>
    </div>

    <template #footer>
      <div class="flex justify-end gap-2 w-full">
        <button
          class="px-4 py-2 rounded-xl text-sm font-medium text-gray-600 bg-gray-100 hover:bg-gray-200"
          @click="handleCancel"
        >
          仅本次完成
        </button>
        <button
          class="px-4 py-2 rounded-xl text-sm font-medium bg-purple-600 text-white hover:bg-purple-700 shadow-md"
          @click="handleConfirm"
        >
          更新计划并完成
        </button>
      </div>
    </template>
  </Modal>
</template>

<script setup lang="ts">
import { ref, watch } from 'vue'
import Modal from '@/components/ui/Modal.vue'
import type { PlanItemDiff } from '@/api/todo'

const props = defineProps<{
  modelValue: boolean
  diffs: PlanItemDiff[]
}>()

const emit = defineEmits<{
  (e: 'update:modelValue', v: boolean): void
  (e: 'confirm', updateIds: number[]): void
  (e: 'cancel'): void
}>()

const visible = ref(props.modelValue)
const selectedIds = ref<Set<number>>(new Set())
const selectAll = ref(true)

watch(
  () => props.modelValue,
  (v) => {
    visible.value = v
    if (v) {
      // 每次打开时默认全选
      selectedIds.value = new Set(props.diffs.map((d) => d.PlanItemID))
      selectAll.value = true
    }
  },
)

watch(visible, (v) => emit('update:modelValue', v))

function toggleAll() {
  if (selectAll.value) {
    selectedIds.value = new Set(props.diffs.map((d) => d.PlanItemID))
  } else {
    selectedIds.value.clear()
  }
}

function handleConfirm() {
  // 强制勾选全选时才能触发更新（这里为了简单，没做单项勾选，按全选处理）
  emit('confirm', Array.from(selectedIds.value))
  visible.value = false
}

function handleCancel() {
  emit('cancel')
  visible.value = false
}
</script>
