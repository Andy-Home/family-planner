import { onBeforeUnmount, type Ref } from 'vue'
import echarts, { type ECharts, type EChartsCoreOption } from '@/utils/echarts'

export function useECharts(containerRef: Ref<HTMLElement | null | undefined>) {
  let instance: ECharts | null = null
  let observer: ResizeObserver | null = null

  const init = (): ECharts | null => {
    if (instance) return instance
    if (!containerRef.value) return null
    instance = echarts.init(containerRef.value)
    if (typeof ResizeObserver !== 'undefined') {
      observer = new ResizeObserver(() => instance?.resize())
      observer.observe(containerRef.value)
    } else {
      window.addEventListener('resize', handleResize)
    }
    return instance
  }

  const handleResize = () => instance?.resize()

  const setOption = (option: EChartsCoreOption, notMerge = true) => {
    init()?.setOption(option, { notMerge })
  }

  const showLoading = (text = '加载中…') => {
    init()?.showLoading({
      text,
      color: '#7c3aed',
      textColor: '#6b7280',
      maskColor: 'rgba(255,255,255,0.6)',
    })
  }

  const hideLoading = () => instance?.hideLoading()
  const clear = () => instance?.clear()

  onBeforeUnmount(() => {
    observer?.disconnect()
    observer = null
    window.removeEventListener('resize', handleResize)
    instance?.dispose()
    instance = null
  })

  return { init, setOption, showLoading, hideLoading, clear }
}
