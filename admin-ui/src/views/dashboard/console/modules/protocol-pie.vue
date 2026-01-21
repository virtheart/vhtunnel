<template>
  <div class="art-card h-105 p-5 mb-5 max-sm:mb-4">
    <div class="art-card-header">
      <div class="title">
        <h4>协议流量分布</h4>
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

  const { tcp, udp, http } = props.stats.traffic.protocol
  
  // Convert to MB for better visualization
  const toMB = (val: number) => parseFloat((val / 1024 / 1024).toFixed(2))

  const data = [
    { value: toMB(tcp), name: 'TCP' },
    { value: toMB(udp), name: 'UDP' },
    { value: toMB(http), name: 'HTTP' }
  ]

  const option = {
    tooltip: {
      trigger: 'item',
      formatter: '{b}: {c} MB ({d}%)'
    },
    legend: {
      bottom: '0',
      left: 'center'
    },
    series: [
      {
        name: '流量协议分布',
        type: 'pie',
        radius: ['40%', '70%'],
        avoidLabelOverlap: false,
        itemStyle: {
          borderRadius: 10,
          borderColor: '#fff',
          borderWidth: 2
        },
        label: {
          show: false,
          position: 'center'
        },
        emphasis: {
          label: {
            show: true,
            fontSize: 20,
            fontWeight: 'bold'
          }
        },
        labelLine: {
          show: false
        },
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