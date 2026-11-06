<template>
  <div class="max-w-5xl mx-auto space-y-4">
    <!-- 面包屑与操作按钮 -->
    <div class="flex flex-col sm:flex-row sm:items-center justify-between gap-3">
      <!-- 面包屑 -->
      <div class="flex items-center gap-2 text-sm text-gray-500">
        <router-link to="/" class="hover:text-purple-600">🏠 首页</router-link>
        <span>/</span>
        <span class="text-gray-700 font-medium">🏋️ 运动管理</span>
      </div>

      <!-- 快捷操作按钮 -->
      <div class="flex gap-2">
        <router-link
          to="/workouts/plans"
          class="px-4 py-2 rounded-xl text-sm font-medium border-2 border-purple-200 text-purple-600 hover:bg-purple-50 transition flex items-center gap-1"
        >
          📋 计划管理
        </router-link>
        <router-link
          to="/workouts/history"
          class="px-4 py-2 rounded-xl text-sm font-medium border-2 border-gray-200 text-gray-600 hover:border-purple-300 hover:text-purple-600 transition flex items-center gap-1"
        >
          📜 历史记录
        </router-link>
        <router-link
          to="/workouts/add"
          class="px-4 py-2 rounded-xl text-sm font-medium bg-purple-600 text-white hover:bg-purple-700 shadow-md transition flex items-center gap-1"
        >
          ➕ 记录锻炼
        </router-link>
      </div>
    </div>

    <div class="bg-white rounded-2xl shadow-md border border-gray-100 p-4">
      <!-- 顶部操作栏 -->
      <div class="flex flex-wrap items-center justify-between mb-4 gap-3">
        <h3 class="font-bold text-gray-700">📈 训练趋势分析</h3>

        <div class="flex items-center gap-4">
          <!-- 视图模式切换 -->
          <div class="flex bg-gray-100 p-1 rounded-lg">
            <button
              v-for="mode in VIEW_MODES"
              :key="mode.value"
              :class="[
                'px-3 py-1 text-xs font-medium rounded-md transition',
                selectedMode === mode.value
                  ? 'bg-white text-purple-600 shadow-sm'
                  : 'text-gray-500 hover:text-gray-700',
              ]"
              @click="selectedMode = mode.value"
            >
              {{ mode.label }}
            </button>
          </div>

          <!-- 时间区间选择 -->
          <div class="flex bg-gray-100 p-1 rounded-lg">
            <button
              v-for="range in TIME_RANGES"
              :key="range.value"
              :class="[
                'px-3 py-1 text-xs font-medium rounded-md transition',
                selectedRange === range.value
                  ? 'bg-white text-purple-600 shadow-sm'
                  : 'text-gray-500 hover:text-gray-700',
              ]"
              @click="selectedRange = range.value"
            >
              {{ range.label }}
            </button>
          </div>
        </div>
      </div>

      <div ref="chartRef" class="w-full h-[520px]" />
      <p v-if="error" class="mt-2 text-center text-sm text-red-500">{{ error }}</p>
    </div>

    <!-- 统计信息 -->
    <div v-if="hasData" class="grid grid-cols-2 sm:grid-cols-4 gap-3">
      <div class="bg-white rounded-xl shadow p-4 text-center">
        <div class="text-2xl font-bold text-purple-600">{{ totalTrainings }}</div>
        <div class="text-xs text-gray-500">训练天数</div>
      </div>
      <div class="bg-white rounded-xl shadow p-4 text-center">
        <div class="text-2xl font-bold text-green-600">{{ totalReps }}</div>
        <div class="text-xs text-gray-500">累计总次数</div>
      </div>
      <div class="bg-white rounded-xl shadow p-4 text-center">
        <div class="text-2xl font-bold text-blue-600">{{ totalScore }}</div>
        <div class="text-xs text-gray-500">累计总积分</div>
      </div>
      <div class="bg-white rounded-xl shadow p-4 text-center">
        <div class="text-2xl font-bold text-orange-500">{{ maxLevel }}</div>
        <div class="text-xs text-gray-500">全动作最高等级</div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted, watch, nextTick } from 'vue'
import { getTrend, type TrendPoint } from '@/api/workout'
import { EXERCISES, getLevelLabel, getLevelName } from '@/utils/workout'
import { useECharts } from '@/composables/useECharts'
import { addDays, startOfDay, formatDateOnly } from '@/utils/date'

const MAX_LEVEL = 10

const TIME_RANGES = [
  { label: '近一周', value: 7 },
  { label: '近一月', value: 30 },
  { label: '近三月', value: 90 },
  { label: '全部', value: -1 },
]

const VIEW_MODES = [
  { label: '全部', value: 'all' },
  { label: '仅积分', value: 'score' },
  { label: '仅等级', value: 'level' },
] as const

const selectedRange = ref<number>(30)
const selectedMode = ref<'all' | 'score' | 'level'>('all')

const allTrendData = ref<Record<string, TrendPoint[]>>({})
const error = ref<string | null>(null)

const visibleExercises = ref<Record<string, boolean>>(
  Object.fromEntries(EXERCISES.map((ex) => [ex, true])),
)

const currentVisibleCount = ref(0)
let datesLength = 0
let zoomDebounceTimer: ReturnType<typeof setTimeout> | null = null

const chartRef = ref<HTMLElement | null>(null)
const { init, setOption, showLoading, hideLoading } = useECharts(chartRef)

const filteredTrendData = computed(() => {
  const filtered: Record<string, TrendPoint[]> = {}
  let startDateStr = ''
  if (selectedRange.value > 0) {
    const startDate = startOfDay(addDays(new Date(), -selectedRange.value))
    startDateStr = formatDateOnly(startDate)
  }

  for (const [ex, data] of Object.entries(allTrendData.value)) {
    if (selectedRange.value === -1) {
      filtered[ex] = data
    } else {
      filtered[ex] = data.filter((d) => d.Date >= startDateStr)
    }
  }
  return filtered
})

const hasData = computed(() => Object.values(allTrendData.value).some((arr) => arr.length > 0))

const totalTrainings = computed(() => {
  const dates = new Set<string>()
  Object.values(filteredTrendData.value)
    .flat()
    .forEach((d) => dates.add(d.Date))
  return dates.size
})
const totalReps = computed(() =>
  Object.values(filteredTrendData.value)
    .flat()
    .reduce((sum, d) => sum + d.TotalReps, 0),
)
const totalScore = computed(() =>
  Math.round(
    Object.values(filteredTrendData.value)
      .flat()
      .reduce((sum, d) => sum + d.TotalScore, 0),
  ),
)
const maxLevel = computed(() => {
  let max = 0
  Object.values(filteredTrendData.value)
    .flat()
    .forEach((d) => {
      if (d.MaxLevel > max) max = d.MaxLevel
    })
  return max
})

const COLORS: Record<string, string> = {
  俯卧撑: '#7c3aed',
  深蹲: '#3b82f6',
  引体向上: '#10b981',
  举腿: '#f59e0b',
  桥: '#ec4899',
  倒立撑: '#06b6d4',
}

async function loadAllData() {
  error.value = null
  showLoading()

  try {
    const results = await Promise.all(
      EXERCISES.map((ex) => getTrend(ex).catch(() => [] as TrendPoint[])),
    )

    const dataMap: Record<string, TrendPoint[]> = {}
    EXERCISES.forEach((ex, idx) => {
      dataMap[ex] = results[idx] ?? []
    })
    allTrendData.value = dataMap

    await nextTick()
    renderChart()
  } catch (e: unknown) {
    error.value = e instanceof Error ? e.message : '加载趋势失败'
    console.error('加载趋势失败', e)
  } finally {
    hideLoading()
  }
}

function renderChart() {
  if (!chartRef.value) return
  const chart = init()
  if (!chart) return

  const dateSet = new Set<string>()
  Object.values(filteredTrendData.value).forEach((data) => {
    data.forEach((d) => dateSet.add(d.Date))
  })

  // 核心优化：向时间轴前后各延伸 14 天，提供足够的缓冲带，保证拖动极度平滑
  if (dateSet.size > 0) {
    const sortedDates = Array.from(dateSet).sort()
    const firstDate = new Date(sortedDates[0])
    const lastDate = new Date(sortedDates[sortedDates.length - 1])

    // 往前推 14 天
    for (let i = 1; i <= 14; i++) {
      dateSet.add(formatDateOnly(addDays(firstDate, -i)))
    }
    // 往后延 14 天
    for (let i = 1; i <= 14; i++) {
      dateSet.add(formatDateOnly(addDays(lastDate, i)))
    }
  }

  const dates = Array.from(dateSet).sort()

  if (dates.length === 0) {
    setOption({
      title: {
        text: '该时间段内暂无训练数据',
        left: 'center',
        top: 'middle',
        textStyle: { color: '#9ca3af', fontSize: 14, fontWeight: 'normal' },
      },
    })
    return
  }

  datesLength = dates.length
  currentVisibleCount.value = datesLength

  // 1. 积分线
  const scoreSeries = EXERCISES.map((ex) => {
    const data = filteredTrendData.value[ex] || []
    const scoreMap = new Map(data.map((d) => [d.Date, d.TotalScore]))

    const scoreData = dates.map((date, _) => {
      const val = scoreMap.get(date)
      if (val !== undefined) return Math.round(val * 10) / 10

      // 缓冲带用最近的数据补齐，保证线不断
      if (data.length > 0) {
        if (date < data[0].Date) return Math.round(data[0].TotalScore * 10) / 10
        if (date > data[data.length - 1].Date)
          return Math.round(data[data.length - 1].TotalScore * 10) / 10
      }

      return null
    })

    const isLevelOnly = selectedMode.value === 'level'
    const showPoint = !isLevelOnly && currentVisibleCount.value <= 40

    return {
      name: ex,
      type: 'line',
      smooth: true,
      symbolSize: showPoint ? 6 : 0,
      connectNulls: true,
      itemStyle: { color: COLORS[ex] },
      lineStyle: { opacity: isLevelOnly ? 0 : 1 },
      areaStyle: { opacity: 0 },
      data: scoreData,
      yAxisIndex: 0,
    }
  })

  // 2. 等级线
  const levelSeries = EXERCISES.map((ex) => {
    const data = filteredTrendData.value[ex] || []
    const levelMap = new Map(data.map((d) => [d.Date, d.MaxLevel]))
    let currentLevel: number | null = null
    const levelData: (number | null)[] = []

    for (let i = 0; i < dates.length; i++) {
      const date = dates[i]
      const val = levelMap.get(date)
      if (val !== undefined) {
        currentLevel = val
      }

      // 如果缓冲带在最前面，且还没有等级，使用初始等级
      if (currentLevel === null && data.length > 0) {
        currentLevel = data[0].MaxLevel
      }

      levelData.push(currentLevel)
    }

    const isScoreOnly = selectedMode.value === 'score'

    return {
      name: `${ex}-等级`,
      type: 'line',
      step: 'end',
      symbolSize: 0,
      connectNulls: true,
      lineStyle: {
        type: 'dashed',
        width: 1.5,
        opacity: isScoreOnly ? 0 : 0.6,
      },
      itemStyle: { color: COLORS[ex] },
      data: levelData,
      yAxisIndex: 1,
      tooltip: { show: false },
    }
  })

  const legendSelected: Record<string, boolean> = {}
  EXERCISES.forEach((ex) => {
    legendSelected[ex] = visibleExercises.value[ex]
  })

  setOption({
    legend: {
      data: EXERCISES,
      top: 0,
      icon: 'circle',
      selected: legendSelected,
    },
    tooltip: {
      trigger: 'axis',
      formatter: (params: any[]) => {
        if (!params.length) return ''
        const date = params[0].axisValue

        // 如果提示框悬浮在延伸出去的假日期上，将其忽略
        const firstRealDate = Object.values(filteredTrendData.value)
          .flat()
          .map((d) => d.Date)
          .sort()[0]
        const lastRealDate = Object.values(filteredTrendData.value)
          .flat()
          .map((d) => d.Date)
          .sort()
          .slice(-1)[0]
        if (date < firstRealDate || date > lastRealDate) return ''

        let html = `<strong>${date}</strong><br/>`

        params.forEach((p) => {
          if (p.value === null || p.value === undefined) return
          if (p.seriesType === 'line' && !p.seriesName.includes('-等级')) {
            const ex = p.seriesName
            if (selectedMode.value === 'level') return

            const score = p.value
            const dataArr = filteredTrendData.value[ex]
            const point = dataArr.find((d) => d.Date === date)

            if (point) {
              const levelName = getLevelName(ex, point.MaxLevel)
              html += `
                <div style="margin-top: 4px;">
                  <span style="display:inline-block;width:8px;height:8px;border-radius:50%;background:${COLORS[ex]};margin-right:6px;"></span>
                  <span>${ex}: 积分 ${score}，等级 ${point.MaxLevel}（${levelName}）</span>
                </div>
              `
            } else {
              const levelS = params.find((ps) => ps.seriesName === `${ex}-等级`)
              if (levelS && levelS.value !== null) {
                const lv = levelS.value
                const levelName = getLevelName(ex, lv as number)
                html += `
                  <div style="margin-top: 4px; opacity: 0.7;">
                    <span style="display:inline-block;width:8px;height:8px;border-radius:50%;background:${COLORS[ex]};margin-right:6px;"></span>
                    <span>${ex}: 休息（等级维持 ${lv}，${levelName}）</span>
                  </div>
                `
              }
            }
          }
        })
        return html
      },
    },
    dataZoom: [
      {
        type: 'inside',
        xAxisIndex: 0,
        zoomOnMouseWheel: true,
        moveOnMouseMove: true,
        startValue: 0,
        endValue: dates.length - 1,
      },
      {
        type: 'slider',
        xAxisIndex: 0,
        bottom: 5,
        height: 24,
        brushSelect: false,
        showDetail: false,
      },
    ],
    grid: { left: 50, right: 50, top: 40, bottom: 80 },
    xAxis: {
      type: 'category',
      data: dates,
      axisLabel: {
        rotate: 45,
        fontSize: 10,
        // ⬇️ 核心修复：加上这两个属性，解决标签堆叠问题
        hideOverlap: true,
        interval: 'auto',

        // 注意：你之前的代码里有一层动态隐藏缓冲区的 interval 回调，这会导致 'auto' 失效
        // 所以改为在 formatter 里处理边界隐藏：
        formatter: (val: string, _: number) => {
          const firstRealDate = Object.values(filteredTrendData.value)
            .flat()
            .map((d) => d.Date)
            .sort()[0]
          const lastRealDate = Object.values(filteredTrendData.value)
            .flat()
            .map((d) => d.Date)
            .sort()
            .slice(-1)[0]

          // 如果是延伸的假日期，返回空字符串隐藏
          if (val < firstRealDate || val > lastRealDate) return ''

          return val.length >= 10 ? val.slice(5) : val
        },
      },
    },
    yAxis: [
      {
        type: 'value',
        name: '积分',
        position: 'left',
        axisLine: { lineStyle: { color: '#7c3aed' } },
        axisLabel: { color: '#7c3aed' },
        show: selectedMode.value !== 'level',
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
        show: selectedMode.value !== 'score',
      },
    ],
    series: [...scoreSeries, ...levelSeries],
  })

  syncLevelLegend()
}

function syncLevelLegend() {
  const chart = init()
  if (!chart) return
  EXERCISES.forEach((ex) => {
    const isVisible = visibleExercises.value[ex]
    chart.dispatchAction({
      type: isVisible ? 'legendSelect' : 'legendUnSelect',
      name: `${ex}-等级`,
    })
  })
}

function handleLegendChange(params: any) {
  const name = params.name
  const selected = params.selected

  if (EXERCISES.includes(name)) {
    const isSelected = selected[name]
    visibleExercises.value[name] = isSelected

    const chart = init()
    if (chart) {
      chart.dispatchAction({
        type: isSelected ? 'legendSelect' : 'legendUnSelect',
        name: `${name}-等级`,
      })
    }
  }
}

function refreshChartSymbols() {
  if (zoomDebounceTimer) clearTimeout(zoomDebounceTimer)

  zoomDebounceTimer = setTimeout(() => {
    const chart = init()
    if (!chart) return

    const showPoint = currentVisibleCount.value <= 40
    const isLevelOnly = selectedMode.value === 'level'
    const symbolSize = !isLevelOnly && showPoint ? 6 : 0

    chart.setOption({
      series: EXERCISES.map((ex) => ({
        name: ex,
        symbolSize: symbolSize,
      })),
    })
  }, 100)
}

watch([selectedRange, selectedMode], () => {
  renderChart()
})

onMounted(async () => {
  await loadAllData()
  const chart = init()
  if (chart) {
    chart.on('legendselectchanged', handleLegendChange)
    chart.on('datazoom', () => {
      const opt = chart.getOption() as any
      if (opt.dataZoom && opt.dataZoom[0]) {
        const start = opt.dataZoom[0].start || 0
        const end = opt.dataZoom[0].end || 100
        currentVisibleCount.value = Math.ceil((datesLength * (end - start)) / 100)
        refreshChartSymbols()
      }
    })
  }
})
</script>
