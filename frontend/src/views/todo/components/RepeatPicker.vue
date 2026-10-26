<template>
    <div class="space-y-3">
        <!-- 重复类型 -->
        <div>
            <label class="block text-sm font-medium text-gray-700 mb-2">重复</label>
            <div class="flex flex-wrap gap-2">
                <button v-for="r in REPEAT_TYPES" :key="r.value" type="button" @click="setType(r.value)" :class="[
                    'px-3 py-1.5 rounded-lg text-sm font-medium transition border',
                    modelValue.RepeatType === r.value
                        ? 'bg-purple-600 text-white border-purple-600'
                        : 'bg-white text-gray-600 border-gray-200 hover:border-purple-300',
                ]">
                    {{ r.label }}
                </button>
            </div>
        </div>

        <!-- 每周：选周几 -->
        <div v-if="modelValue.RepeatType === 'weekly'">
            <label class="block text-sm font-medium text-gray-700 mb-2">选择周几</label>
            <div class="flex gap-1.5">
                <button v-for="(day, idx) in WEEK_DAYS" :key="idx" type="button" @click="toggleWeekDay(idx)" :class="[
                    'w-10 h-10 rounded-lg text-sm font-medium transition border',
                    isWeekDaySelected(idx)
                        ? 'bg-purple-600 text-white border-purple-600'
                        : 'bg-white text-gray-600 border-gray-200 hover:border-purple-300',
                ]">
                    {{ day }}
                </button>
            </div>
            <div v-if="weekDayList.length === 0" class="text-xs text-red-500 mt-1.5">
                请至少选择一天
            </div>
        </div>

        <!-- 每月：选几号 -->
        <div v-if="modelValue.RepeatType === 'monthly'">
            <label class="block text-sm font-medium text-gray-700 mb-2">选择日期</label>
            <div class="grid grid-cols-7 gap-1">
                <button v-for="d in 31" :key="d" type="button" @click="toggleMonthDay(d)" :class="[
                    'h-8 rounded-md text-xs font-medium transition border',
                    isMonthDaySelected(d)
                        ? 'bg-purple-600 text-white border-purple-600'
                        : 'bg-white text-gray-600 border-gray-200 hover:border-purple-300',
                ]">
                    {{ d }}
                </button>
            </div>
            <div v-if="monthDayList.length === 0" class="text-xs text-red-500 mt-1.5">
                请至少选择一天
            </div>
        </div>

        <!-- 自定义：每 N 天 -->
        <div v-if="modelValue.RepeatType === 'custom'" class="flex items-center gap-2">
            <span class="text-sm text-gray-500">每隔</span>
            <input :value="modelValue.RepeatInterval" @input="updateInterval" type="number" min="1"
                class="w-20 rounded-xl border-gray-200 p-2 text-sm text-center focus:border-purple-400 focus:ring-2 focus:ring-purple-200" />
            <span class="text-sm text-gray-500">天</span>
        </div>

        <!-- 预览 -->
        <div v-if="modelValue.RepeatType !== 'none'" class="p-2.5 bg-purple-50 rounded-xl text-xs text-purple-700">
            📅 下次安排：{{ previewText }}
        </div>
    </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import {
    REPEAT_TYPES,
    WEEK_DAYS,
    describeRepeatForm,
    type RepeatForm,
} from '@/utils/repeat'

const props = defineProps<{
    modelValue: RepeatForm
}>()

const emit = defineEmits<{
    (e: 'update:modelValue', value: RepeatForm): void
}>()

const weekDayList = computed(() =>
    props.modelValue.RepeatDaysOfWeek
        ? props.modelValue.RepeatDaysOfWeek.split(',').filter(Boolean).map(Number)
        : []
)

const monthDayList = computed(() =>
    props.modelValue.RepeatDaysOfMonth
        ? props.modelValue.RepeatDaysOfMonth.split(',').filter(Boolean).map(Number)
        : []
)

function setType(type: string) {
    const next = { ...props.modelValue, RepeatType: type }
    // 切换类型时保留已选的周几/日期，但换个语义时清空
    if (type !== 'weekly') next.RepeatDaysOfWeek = ''
    if (type !== 'monthly') next.RepeatDaysOfMonth = ''
    emit('update:modelValue', next)
}

function toggleWeekDay(idx: number) {
    const list = [...weekDayList.value]
    const pos = list.indexOf(idx)
    if (pos >= 0) list.splice(pos, 1)
    else list.push(idx)
    list.sort((a, b) => a - b)
    emit('update:modelValue', {
        ...props.modelValue,
        RepeatDaysOfWeek: list.join(','),
    })
}

function isWeekDaySelected(idx: number): boolean {
    return weekDayList.value.includes(idx)
}

function toggleMonthDay(d: number) {
    const list = [...monthDayList.value]
    const pos = list.indexOf(d)
    if (pos >= 0) list.splice(pos, 1)
    else list.push(d)
    list.sort((a, b) => a - b)
    emit('update:modelValue', {
        ...props.modelValue,
        RepeatDaysOfMonth: list.join(','),
    })
}

function isMonthDaySelected(d: number): boolean {
    return monthDayList.value.includes(d)
}

function updateInterval(e: Event) {
    const target = e.target as HTMLInputElement
    const val = parseInt(target.value) || 1
    emit('update:modelValue', { ...props.modelValue, RepeatInterval: val })
}

const previewText = computed(() => describeRepeatForm(props.modelValue))

</script>