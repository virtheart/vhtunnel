<template>
  <div class="art-card h-105 p-5 mb-5 max-sm:mb-4">
    <div class="art-card-header">
      <div class="title">
        <h4>全网流量趋势 (24H)</h4>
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

  const trend = props.stats.traffic.trend
  const xAxisData = trend.map(t => t.time)
  const inData = trend.map(t => (t.in / 1024 / 1024).toFixed(2)) // MB
  const outData = trend.map(t => (t.out / 1024 / 1024).toFixed(2)) // MB

  const option = {
    tooltip: {
      trigger: 'axis'
    },
    legend: {
      data: ['入站流量 (MB)', '出站流量 (MB)'],
      bottom: 0
    },
    grid: {
      left: '3%',
      right: '4%',
      bottom: '10%',
      top: '10%',
      containLabel: true
    },
    xAxis: {
      type: 'category',
      boundaryGap: false,
      data: xAxisData
    },
    yAxis: {
      type: 'value'
    },
    series: [
      {
        name: '入站流量 (MB)',
        type: 'line',
        smooth: true,
        areaStyle: { opacity: 0.1 },
        data: inData,
        itemStyle: { color: '#10b981' }
      },
      {
        name: '出站流量 (MB)',
        type: 'line',
        smooth: true,
        areaStyle: { opacity: 0.1 },
        data: outData,
        itemStyle: { color: '#3b82f6' }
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