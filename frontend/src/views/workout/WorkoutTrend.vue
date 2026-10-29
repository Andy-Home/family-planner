<template>
  <div class="space-y-4">
    <!-- 动作切换 -->
    <div class="bg-white rounded-2xl shadow-md border border-gray-100 p-4">
      <div class="flex flex-wrap gap-2">
        <button
          v-for="ex in EXERCISES"
          :key="ex"
          :class="[
            'px-4 py-2 rounded-xl text-sm font-medium transition',
            selectedExercise === ex
              ? 'bg-purple-600 text-white'
              : 'bg-gray-100 text-gray-700 hover:bg-gray-200',
          ]"
          @click="selectedExercise = ex"
        >
          {{ ex }}
        </button>
      </div>
    </div>

    <!-- 图表 -->
    <div class="bg-white rounded-2xl shadow-md border border-gray-100 p-4">
      <div
        ref="chartRef"
        class="w-full h-96"
      />
      <p
        v-if="error"
        class="mt-2 text-center text-sm text-red-500"
      >
        {{ error }}
      </p>
    </div>

    <!-- 等级进阶历程 -->
    <div
      v-if="levelProgression.length > 0"
      class="bg-white rounded-2xl shadow-md border border-gray-100 p-4"
    >
      <h3 class="font-bold text-sm text-gray-700 mb-3">
        🏆 进阶历程
      </h3>
      <div class="space-y-2">
        <div
          v-for="(item, idx) in levelProgression"
          :key="item.level"
          class="flex items-center gap-3 text-sm"
        >
          <span class="w-24 text-gray-500 flex-shrink-0">{{ item.date }}</span>
          <span
            class="px-2 py-0.5 rounded-full bg-purple-100 text-purple-700 font-semibold text-xs"
          >
            （{{ getLevelLabel(item.level) }}）
          </span>
          <span class="text-gray-700">{{ item.name }}</span>
          <span
            v-if="idx === 0"
            class="text-xs bg-yellow-100 text-yellow-700 px-2 py-0.5 rounded-full font-medium"
          >
            🎉 突破
          </span>
        </div>
      </div>
    </div>

    <!-- 统计信息 -->
    <div
      v-if="trendData.length > 0"
      class="grid grid-cols-2 sm:grid-cols-4 gap-3"
    >
      <div class="bg-white rounded-xl shadow p-4 text-center">
        <div class="text-2xl font-bold text-purple-600">
          {{ trendData.length }}
        </div>
        <div class="text-xs text-gray-500">
          训练次数
        </div>
      </div>
      <div class="bg-white rounded-xl shadow p-4 text-center">
        <div class="text-2xl font-bold text-green-600">
          （{{ getLevelLabel(maxLevel) }}）{{ maxLevelName }}
        </div>
        <div class="text-xs text-gray-500">
          最高等级
        </div>
      </div>
      <div class="bg-white rounded-xl shadow p-4 text-center">
        <div class="text-2xl font-bold text-blue-600">
          {{ totalReps }}
        </div>
        <div class="text-xs text-gray-500">
          累计次数
        </div>
      </div>
      <div class="bg-white rounded-xl shadow p-4 text-center">
        <div class="text-2xl font-bold text-red-600">
          {{ totalScore }}
        </div>
        <div class="text-xs text-gray-500">
          累计积分
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted, watch, nextTick } from 'vue'
import { getTrend, type TrendPoint } from '@/api/workout'
import { EXERCISES, getLevelLabel, getLevelName } from '@/utils/workout'
import { useECharts } from '@/composables/useECharts'

// 等级上限，和后端/规则保持一致
const MAX_LEVEL = 10

const selectedExercise = ref<string>(EXERCISES[0] ?? '俯卧撑')
const trendData = ref<TrendPoint[]>([])
const error = ref<string | null>(null)

const chartRef = ref<HTMLElement | null>(null)
const { setOption, showLoading, hideLoading } = useECharts(chartRef)

const totalReps = computed(() => trendData.value.reduce((sum, d) => sum + d.TotalReps, 0))
const totalScore = computed(() =>
  Math.round(trendData.value.reduce((sum, d) => sum + d.TotalScore, 0)),
)
const maxLevel = computed(() =>
  trendData.value.length > 0 ? Math.max(...trendData.value.map((d) => d.MaxLevel)) : 0,
)
const maxLevelName = computed(() =>
  trendData.value.length > 0 ? getLevelName(selectedExercise.value, maxLevel.value) : '',
)

interface LevelProgression {
  level: number
  date: string
  name: string
}

const levelProgression = computed<LevelProgression[]>(() => {
  // 防御：若后端不保证顺序，先按日期升序
  const sorted = [...trendData.value].sort((a, b) => a.Date.localeCompare(b.Date))
  const firstAppear = new Map<number, string>()
  for (const d of sorted) {
    if (!firstAppear.has(d.MaxLevel)) {
      firstAppear.set(d.MaxLevel, d.Date)
    }
  }
  return Array.from(firstAppear.entries())
    .sort((a, b) => b[0] - a[0])
    .map(([level, date]) => ({
      level,
      date,
      name: getLevelName(selectedExercise.value, level),
    }))
})

// 请求序号：防止快速切换动作时旧响应覆盖新数据
let reqSeq = 0

async function loadTrend() {
  const seq = ++reqSeq
  error.value = null
  showLoading()

  try {
    const data = await getTrend(selectedExercise.value)
    if (seq !== reqSeq) return // 已过期，丢弃
    trendData.value = data ?? []
    await nextTick()
    renderChart()
  } catch (e: unknown) {
    if (seq !== reqSeq) return
    error.value = e instanceof Error ? e.message : '加载趋势失败'
    console.error('加载趋势失败', e)
  } finally {
    if (seq === reqSeq) hideLoading()
  }
}

function renderChart() {
  if (!chartRef.value) return

  // 空数据：清空并显示占位
  if (trendData.value.length === 0) {
    setOption({
      title: {
        text: '暂无训练数据',
        left: 'center',
        top: 'middle',
        textStyle: { color: '#9ca3af', fontSize: 14, fontWeight: 'normal' },
      },
    })
    return
  }

  const dates = trendData.value.map((d) => d.Date)
  const scores = trendData.value.map((d) => Math.round(d.TotalScore * 10) / 10)
  const levels = trendData.value.map((d) => d.MaxLevel)

  // 等级突破点：每个等级首次出现的日期
  const breakthroughPoints: { value: [string, number]; level: number }[] = []
  const seenLevels = new Set<number>()
  for (const d of trendData.value) {
    if (!seenLevels.has(d.MaxLevel)) {
      seenLevels.add(d.MaxLevel)
      breakthroughPoints.push({ value: [d.Date, d.MaxLevel], level: d.MaxLevel })
    }
  }

  setOption({
    tooltip: {
      trigger: 'axis',
      formatter: (params: any) => {
        const first = Array.isArray(params) ? params[0] : params
        const p: TrendPoint | undefined = trendData.value[first?.dataIndex]
        if (!p) return ''
        const levelName = getLevelName(selectedExercise.value, p.MaxLevel)
        return `<strong>${p.Date}</strong><br/>
                积分：${p.TotalScore.toFixed(1)}<br/>
                次数：${p.TotalReps}<br/>
                最高等级：（${getLevelLabel(p.MaxLevel)}）${levelName}`
      },
    },
    legend: { data: ['训练积分', '最高等级'], bottom: 0 },
    grid: { left: 60, right: 90, top: 30, bottom: 50 },
    xAxis: {
      type: 'category',
      data: dates,
      axisLabel: {
        rotate: 45,
        fontSize: 10,
        formatter: (val: string) => (val.length >= 10 ? val.slice(5) : val),
      },
    },
    yAxis: [
      {
        type: 'value',
        name: '积分',
        position: 'left',
        axisLine: { lineStyle: { color: '#7c3aed' } },
        axisLabel: { color: '#7c3aed' },
      },
      {
        type: 'value',
        name: '等级',
        position: 'right',
        min: 0,
        max: MAX_LEVEL,
        interval: 1,
        axisLine: { lineStyle: { color: '#16a34a' } },
        axisLabel: {
          color: '#16a34a',
          fontSize: 10,
          formatter: (val: number) =>
            val < 1 || val > MAX_LEVEL ? '' : `（${getLevelLabel(val)}）`,
        },
      },
    ],
    series: [
      {
        name: '训练积分',
        type: 'line',
        data: scores,
        smooth: true,
        symbolSize: 6,
        itemStyle: { color: '#7c3aed' },
        areaStyle: {
          color: {
            type: 'linear',
            x: 0,
            y: 0,
            x2: 0,
            y2: 1,
            colorStops: [
              { offset: 0, color: 'rgba(124,58,237,0.3)' },
              { offset: 1, color: 'rgba(124,58,237,0.05)' },
            ],
          },
        },
      },
      {
        name: '最高等级',
        type: 'line',
        yAxisIndex: 1,
        data: levels,
        smooth: false,
        symbolSize: 8,
        itemStyle: { color: '#16a34a' },
        lineStyle: { type: 'dashed', width: 2 },
        markPoint: {
          symbol: 'pin',
          symbolSize: 40,
          data: breakthroughPoints.map((bp) => ({
            name: `(${getLevelLabel(bp.level)})`,
            value: bp.value[1],
            xAxis: bp.value[0],
            yAxis: bp.value[1],
            itemStyle: { color: '#f59e0b' },
            label: {
              formatter: `${getLevelLabel(bp.level)}`,
              fontSize: 10,
              color: '#fff',
              fontWeight: 'bold',
            },
          })),
        },
      },
    ],
  })
}

watch(selectedExercise, loadTrend)
onMounted(loadTrend)
</script>
