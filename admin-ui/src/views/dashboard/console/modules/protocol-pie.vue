<template>
  <div class="glass-card h-80 p-6">
    <div class="flex items-center justify-between mb-6">
      <h4 class="text-lg font-bold text-gray-800 dark:text-white">协议流量分布</h4>
      <div class="p-2 bg-indigo-50 dark:bg-indigo-900/20 rounded-lg">
        <Icon icon="ri:pie-chart-line" class="text-indigo-500 text-xl" />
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

  const { tcp, udp, http } = props.stats.traffic.protocol
  
  // Convert to MB for better visualization
  const toMB = (val: number) => parseFloat((val / 1024 / 1024).toFixed(2))

  const data = [
    { value: toMB(tcp), name: 'TCP', itemStyle: { color: '#6366f1' } },
    { value: toMB(udp), name: 'UDP', itemStyle: { color: '#ec4899' } },
    { value: toMB(http), name: 'HTTP', itemStyle: { color: '#10b981' } }
  ]

  const option = {
    tooltip: {
      trigger: 'item',
      backgroundColor: 'rgba(255, 255, 255, 0.9)',
      borderColor: '#e5e7eb',
      textStyle: { color: '#374151' },
      formatter: '{b}: {c} MB ({d}%)'
    },
    legend: {
      bottom: '0',
      left: 'center',
      textStyle: { color: '#6b7280' }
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
            fontSize: 18,
            fontWeight: 'bold',
            color: '#374151'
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