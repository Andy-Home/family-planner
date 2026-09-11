<template>
  <div class="max-w-4xl mx-auto space-y-4">

    <!-- 动作切换 -->
    <div class="bg-white rounded-2xl shadow-md border border-gray-100 p-4">
      <div class="flex flex-wrap gap-2">
        <button v-for="ex in EXERCISES" :key="ex" @click="selectedExercise = ex"
          :class="['px-4 py-2 rounded-xl text-sm font-medium transition',
                   selectedExercise === ex ? 'bg-purple-600 text-white' : 'bg-gray-100 text-gray-700 hover:bg-gray-200']">
          {{ ex }}
        </button>
      </div>
    </div>

    <!-- 图表 -->
    <div class="bg-white rounded-2xl shadow-md border border-gray-100 p-4">
      <div ref="chartRef" class="w-full h-96"></div>
    </div>

    <!-- 统计信息 -->
    <div v-if="trendData.length > 0" class="grid grid-cols-2 sm:grid-cols-4 gap-3">
      <div class="bg-white rounded-xl shadow p-4 text-center">
        <div class="text-2xl font-bold text-purple-600">{{ trendData.length }}</div>
        <div class="text-xs text-gray-500">训练次数</div>
      </div>
      <div class="bg-white rounded-xl shadow p-4 text-center">
        <div class="text-2xl font-bold text-green-600">{{ Math.max(...trendData.map(d => d.MaxLevel)) }}</div>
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
import { EXERCISES, getLevelLabel } from '@/utils/workout'

const selectedExercise = ref('俯卧撑')
const trendData = ref<TrendPoint[]>([])
const chartRef = ref<HTMLElement>()
let chart: echarts.ECharts | null = null

const totalReps = computed(() => trendData.value.reduce((sum, d) => sum + d.TotalReps, 0))
const totalScore = computed(() => Math.round(trendData.value.reduce((sum, d) => sum + d.TotalScore, 0)))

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

  chart.setOption({
    tooltip: {
      trigger: 'axis',
      formatter: (params: any) => {
        const idx = params[0].dataIndex
        const p = trendData.value[idx]
        return `<strong>${p.Date}</strong><br/>
                积分: ${p.TotalScore.toFixed(1)}<br/>
                次数: ${p.TotalReps}<br/>
                最高等级: （${getLevelLabel(p.MaxLevel)}）`
      },
    },
    legend: { data: ['训练积分', '最高等级'], bottom: 0 },
    grid: { left: 50, right: 50, top: 30, bottom: 50 },
    xAxis: {
      type: 'category',
      data: dates,
      axisLabel: {
        rotate: 45,
        fontSize: 10,
        formatter: (val: string) => val.slice(5), // 只显示 MM-DD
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
          formatter: (val: number) => getLevelLabel(val),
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
        smooth: true,
        symbolSize: 6,
        itemStyle: { color: '#16a34a' },
        lineStyle: { type: 'dashed' },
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