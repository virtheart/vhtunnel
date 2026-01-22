<template>
  <div class="glass-card h-80 p-6">
    <div class="flex items-center justify-between mb-6">
      <h4 class="text-lg font-bold text-gray-800 dark:text-white">套餐分布</h4>
      <div class="p-2 bg-pink-50 dark:bg-pink-900/20 rounded-lg">
        <Icon icon="ri:vip-crown-line" class="text-pink-500 text-xl" />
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

  const distribution = props.stats.finance.plan_distribution || []
  const data = distribution.map(d => ({ value: d.count, name: d.name }))

  const option = {
    tooltip: {
      trigger: 'item',
      backgroundColor: 'rgba(255, 255, 255, 0.9)',
      borderColor: '#e5e7eb',
      textStyle: { color: '#374151' }
    },
    legend: {
      top: '5%',
      left: 'center',
      textStyle: { color: '#6b7280' }
    },
    series: [
      {
        name: '套餐分布',
        type: 'pie',
        radius: ['40%', '70%'],
        avoidLabelOverlap: false,
        itemStyle: {
          borderRadius: 10,
          borderColor: '#fff',
          borderWidth: 2
        },
        label: { show: false, position: 'center' },
        emphasis: {
          label: {
            show: true,
            fontSize: 18,
            fontWeight: 'bold',
            color: '#374151'
          }
        },
        labelLine: { show: false },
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