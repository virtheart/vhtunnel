<template>
  <div class="glass-card h-80 p-6">
    <div class="flex items-center justify-between mb-6">
      <h4 class="text-lg font-bold text-gray-800 dark:text-white">用户增长趋势 (近7天)</h4>
      <div class="p-2 bg-cyan-50 dark:bg-cyan-900/20 rounded-lg">
        <Icon icon="ri:user-add-line" class="text-cyan-500 text-xl" />
      </div>
    </div>
    <div ref="chartRef" class="w-full h-[calc(100%-3rem)]"></div>
  </div>
</template>

<script setup lang="ts">
import * as echarts from 'echarts'
import { DashboardStats } from '@/api/dashboard'
import { ref, watch, onUnmounted, nextTick } from 'vue'
import { Icon } from '@iconify/vue'

const props = defineProps<{
  stats: DashboardStats | null
}>()

const chartRef = ref<HTMLElement>()
let chart: echarts.ECharts | null = null

const initChart = () => {
  if (chartRef.value) {
    chart = echarts.init(chartRef.value)
    renderChart()
  }
}

const renderChart = () => {
  if (!chart || !props.stats) return

  const trend = props.stats.users.trend || []
  const xAxisData = trend.map(t => t.date.substring(5))
  const data = trend.map(t => t.count)

  const option = {
    tooltip: {
      trigger: 'axis',
      backgroundColor: 'rgba(255, 255, 255, 0.9)',
      borderColor: '#e5e7eb',
      textStyle: { color: '#374151' },
      axisPointer: {
        lineStyle: {
          color: '#9ca3af',
          type: 'dashed'
        }
      }
    },
    grid: {
      left: '2%',
      right: '2%',
      bottom: '3%',
      top: '10%',
      containLabel: true
    },
    xAxis: {
      type: 'category',
      boundaryGap: false,
      data: xAxisData,
      axisLine: { show: false },
      axisTick: { show: false },
      axisLabel: { color: '#9ca3af' }
    },
    yAxis: {
      type: 'value',
      minInterval: 1,
      splitLine: {
        lineStyle: { type: 'dashed', color: '#f3f4f6' }
      },
      axisLabel: { color: '#9ca3af' }
    },
    series: [
      {
        name: '新增用户',
        type: 'line',
        smooth: true,
        showSymbol: false,
        lineStyle: { width: 3 },
        areaStyle: {
          opacity: 0.8,
          color: new echarts.graphic.LinearGradient(0, 0, 0, 1, [
            { offset: 0, color: 'rgba(6, 182, 212, 0.4)' }, // Cyan-500
            { offset: 1, color: 'rgba(6, 182, 212, 0.01)' }
          ])
        },
        data: data,
        itemStyle: { color: '#06b6d4' }
      }
    ]
  }

  chart.setOption(option)
}

watch(() => props.stats, () => {
  if (chart) {
    renderChart()
  } else {
    nextTick(() => initChart())
  }
})

onUnmounted(() => {
  chart?.dispose()
})

window.addEventListener('resize', () => chart?.resize())
</script>