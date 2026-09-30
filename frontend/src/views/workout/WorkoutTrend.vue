<template>
  <div class="space-y-4">
    <!-- 动作切换 -->
    <div class="bg-white rounded-2xl shadow-md border border-gray-100 p-4">
      <div class="flex flex-wrap gap-2">
        <button
          v-for="ex in EXERCISES"
          :key="ex"
          @click="selectedExercise = ex"
          :class="[
            'px-4 py-2 rounded-xl text-sm font-medium transition',
            selectedExercise === ex ? 'bg-purple-600 text-white' : 'bg-gray-100 text-gray-700 hover:bg-gray-200',
          ]"
        >
          {{ ex }}
        </button>
      </div>
    </div>

    <!-- 图表 -->
    <div class="bg-white rounded-2xl shadow-md border border-gray-100 p-4">
      <div ref="chartRef" class="w-full h-96"></div>
    </div>

    <!-- 等级进阶历程 -->
    <div v-if="levelProgression.length > 0" class="bg-white rounded-2xl shadow-md border border-gray-100 p-4">
      <h3 class="font-bold text-sm text-gray-700 mb-3">🏆 进阶历程</h3>
      <div class="space-y-2">
        <div
          v-for="(item, idx) in levelProgression"
          :key="idx"
          class="flex items-center gap-3 text-sm"
        >
          <span class="w-24 text-gray-500 flex-shrink-0">{{ item.date }}</span>
          <span class="px-2 py-0.5 rounded-full bg-purple-100 text-purple-700 font-semibold text-xs">
            （{{ getLevelLabel(item.level) }}）
          </span>
          <span class="text-gray-700">{{ item.name }}</span>
          <span v-if="idx === 0" class="text-xs bg-yellow-100 text-yellow-700 px-2 py-0.5 rounded-full font-medium">
            🎉 突破
          </span>
        </div>
      </div>
    </div>

    <!-- 统计信息 -->
    <div v-if="trendData.length > 0" class="grid grid-cols-2 sm:grid-cols-4 gap-3">
      <div class="bg-white rounded-xl shadow p-4 text-center">
        <div class="text-2xl font-bold text-purple-600">{{ trendData.length }}</div>
        <div class="text-xs text-gray-500">训练次数</div>
      </div>
      <div class="bg-white rounded-xl shadow p-4 text-center">
        <div class="text-2xl font-bold text-green-600">
          （{{ getLevelLabel(maxLevel) }}）{{ maxLevelName }}
        </div>
        <div class="text-xs text-gray-500">最高等级</div>
      </div>
      <div class="bg-white rounded-xl shadow p-4 text-center">
        <div class="text-2xl font-bold text-blue-600">{{ totalReps }}</div>
        <div class="text-xs text-gray-500">累计次数</div>
      </div>
      <div class="bg-white rounded-xl shadow p-4 text-center">
        <div class="text-2xl font-bold text-red-600">{{ totalScore }}</div>
        <div class="text-xs text-gray-500">累计积分</div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted, watch, nextTick } from 'vue'
import * as echarts from 'echarts'
import { getTrend, type TrendPoint } from '@/api/workout'
import { EXERCISES, getLevelLabel, getLevelName } from '@/utils/workout'

const selectedExercise = ref('俯卧撑')
const trendData = ref<TrendPoint[]>([])
const chartRef = ref<HTMLElement>()
let chart: echarts.ECharts | null = null

const totalReps = computed(() => trendData.value.reduce((sum, d) => sum + d.TotalReps, 0))
const totalScore = computed(() => Math.round(trendData.value.reduce((sum, d) => sum + d.TotalScore, 0)))
const maxLevel = computed(() => trendData.value.length > 0 ? Math.max(...trendData.value.map(d => d.MaxLevel)) : 0)
const maxLevelName = computed(() => getLevelName(selectedExercise.value, maxLevel.value))

// 进阶历程：找出每个等级首次出现的日期
interface LevelProgression {
  level: number
  date: string
  name: string
}

const levelProgression = computed<LevelProgression[]>(() => {
  const firstAppear = new Map<number, string>()
  for (const d of trendData.value) {
    if (!firstAppear.has(d.MaxLevel)) {
      firstAppear.set(d.MaxLevel, d.Date)
    }
  }
  // 按等级从高到低排序，最近突破的在前
  return Array.from(firstAppear.entries())
    .sort((a, b) => b[0] - a[0])
    .map(([level, date]) => ({
      level,
      date,
      name: getLevelName(selectedExercise.value, level),
    }))
})

const loadTrend = async () => {
  try {
    trendData.value = await getTrend(selectedExercise.value)
    renderChart()
  } catch (error) {
    console.error('加载趋势失败', error)
  }
}

const renderChart = async () => {
  await nextTick()
  if (!chartRef.value) return
  if (!chart) {
    chart = echarts.init(chartRef.value)
  }

  const dates = trendData.value.map(d => d.Date)
  const scores = trendData.value.map(d => Math.round(d.TotalScore * 10) / 10)
  const levels = trendData.value.map(d => d.MaxLevel)

  // 找出等级突破的日期（等级首次出现的点）
  const breakthroughPoints: { value: [string, number]; level: number }[] = []
  const seenLevels = new Set<number>()
  for (let i = 0; i < trendData.value.length; i++) {
    const d = trendData.value[i]
    if (!seenLevels.has(d.MaxLevel)) {
      seenLevels.add(d.MaxLevel)
      breakthroughPoints.push({
        value: [d.Date, d.MaxLevel],
        level: d.MaxLevel,
      })
    }
  }

  chart.setOption({
    tooltip: {
      trigger: 'axis',
      formatter: (params: any) => {
        const idx = params[0].dataIndex
        const p = trendData.value[idx]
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
        formatter: (val: string) => val.slice(5),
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
        max: 10,
        interval: 1,
        axisLine: { lineStyle: { color: '#16a34a' } },
        axisLabel: {
          color: '#16a34a',
          fontSize: 10,
          formatter: (val: number) => {
            if (val < 1 || val > 10) return ''
            return `（${getLevelLabel(val)}）`
          },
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
            x: 0, y: 0, x2: 0, y2: 1,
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
        // 标记等级突破点
        markPoint: {
          symbol: 'pin',
          symbolSize: 40,
          data: breakthroughPoints.map(bp => ({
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

onMounted(() => {
  loadTrend()
  window.addEventListener('resize', () => chart?.resize())
})
</script>