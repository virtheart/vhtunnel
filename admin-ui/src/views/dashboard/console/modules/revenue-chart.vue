<template>
  <div class="glass-card h-80 p-6">
    <div class="flex items-center justify-between mb-6">
      <h4 class="text-lg font-bold text-gray-800 dark:text-white">营收趋势 (近7天)</h4>
      <div class="p-2 bg-orange-50 dark:bg-orange-900/20 rounded-lg">
        <Icon icon="ri:money-cny-circle-line" class="text-orange-500 text-xl" />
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

  const trend = props.stats.finance.revenue_trend || []
  const xAxisData = trend.map(t => t.date.substring(5)) // MM-DD
  const data = trend.map(t => (t.amount / 100).toFixed(2)) // Convert cents to yuan

  const option = {
    tooltip: {
      trigger: 'axis',
      backgroundColor: 'rgba(255, 255, 255, 0.9)',
      borderColor: '#e5e7eb',
      textStyle: { color: '#374151' },
      formatter: '日期: {b}<br/>营收: ¥{c}',
      axisPointer: { type: 'shadow' }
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
      data: xAxisData,
      axisTick: { show: false },
      axisLine: { show: false },
      axisLabel: { color: '#9ca3af' }
    },
    yAxis: {
      type: 'value',
      axisLabel: {
        formatter: '¥{value}',
        color: '#9ca3af'
      },
      splitLine: {
        lineStyle: { type: 'dashed', color: '#f3f4f6' }
      }
    },
    series: [
      {
        name: '营收',
        type: 'bar',
        barWidth: '30%',
        data: data,
        itemStyle: {
          borderRadius: [4, 4, 0, 0],
          color: new echarts.graphic.LinearGradient(0, 0, 0, 1, [
            { offset: 0, color: '#f97316' }, // Orange-500
            { offset: 1, color: '#fdba74' }  // Orange-300
          ])
        }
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