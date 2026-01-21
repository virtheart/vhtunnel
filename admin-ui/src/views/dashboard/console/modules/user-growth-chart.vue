<template>
  <div class="art-card h-105 p-5 mb-5 max-sm:mb-4">
    <div class="art-card-header">
      <div class="title">
        <h4>用户增长趋势 (近7天)</h4>
      </div>
    </div>
    <div ref="chartRef" style="height: calc(100% - 40px); width: 100%"></div>
  </div>
</template>

<script setup lang="ts">
import * as echarts from 'echarts'
import { DashboardStats } from '@/api/dashboard'
import { ref, watch, onUnmounted, nextTick } from 'vue'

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
      trigger: 'axis'
    },
    grid: {
      left: '3%',
      right: '4%',
      bottom: '3%',
      top: '10%',
      containLabel: true
    },
    xAxis: {
      type: 'category',
      boundaryGap: false,
      data: xAxisData
    },
    yAxis: {
      type: 'value',
      minInterval: 1
    },
    series: [
      {
        name: '新增用户',
        type: 'line',
        stack: 'Total',
        smooth: true,
        lineStyle: { width: 0 },
        showSymbol: false,
        areaStyle: {
          opacity: 0.8,
          color: new echarts.graphic.LinearGradient(0, 0, 0, 1, [
            { offset: 0, color: 'rgb(128, 255, 165)' },
            { offset: 1, color: 'rgb(1, 191, 236)' }
          ])
        },
        emphasis: { focus: 'series' },
        data: data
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