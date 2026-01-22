<template>
  <div class="glass-card h-96 p-6">
    <div class="flex items-center justify-between mb-6">
      <h4 class="text-lg font-bold text-gray-800 dark:text-white">全网并发趋势 (24H)</h4>
      <div class="p-2 bg-purple-50 dark:bg-purple-900/20 rounded-lg">
        <Icon icon="ri:pulse-line" class="text-purple-500 text-xl" />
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

  const trend = props.stats.nodes.concurrency_trend
  const xAxisData = trend.map(t => t.time)
  const values = trend.map(t => t.value)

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
    legend: {
      data: ['并发连接数'],
      bottom: 0,
      itemWidth: 12,
      itemHeight: 12,
      textStyle: { color: '#6b7280' }
    },
    grid: {
      left: '2%',
      right: '2%',
      bottom: '10%',
      top: '5%',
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
      splitLine: {
        lineStyle: { type: 'dashed', color: '#f3f4f6' }
      },
      axisLabel: { color: '#9ca3af' }
    },
    series: [
      {
        name: '并发连接数',
        type: 'line',
        smooth: true,
        showSymbol: false,
        lineStyle: { width: 3 },
        areaStyle: {
          opacity: 0.8,
          color: new echarts.graphic.LinearGradient(0, 0, 0, 1, [
            { offset: 0, color: 'rgba(139, 92, 246, 0.4)' },
            { offset: 1, color: 'rgba(139, 92, 246, 0.01)' }
          ])
        },
        data: values,
        itemStyle: { color: '#8b5cf6' }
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