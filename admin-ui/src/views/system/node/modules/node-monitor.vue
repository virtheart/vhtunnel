<template>
  <ElDialog
    v-model="visible"
    title="节点监控与详情"
    width="800px"
    append-to-body
    :before-close="handleClose"
  >
    <div class="flex flex-col gap-4">
      <!-- 节点详情 -->
      <ElCard shadow="never">
        <template #header>
          <div class="flex items-center justify-between">
            <span class="font-bold">节点信息</span>
            <ElTag :type="data.status === 'online' ? 'success' : 'info'">{{ data.status === 'online' ? '在线' : '离线' }}</ElTag>
          </div>
        </template>
        <div class="grid grid-cols-2 gap-4 text-sm">
          <div><span class="text-gray-500">节点名称：</span>{{ data.name }}</div>
          <div><span class="text-gray-500">IP地址：</span>{{ data.ip }}</div>
          <div><span class="text-gray-500">绑定端口：</span>{{ data.bind_port }}</div>
          <div><span class="text-gray-500">区域：</span>{{ data.region || '-' }}</div>
          <div class="col-span-2">
            <span class="text-gray-500">Secret：</span>
            <span v-if="secret" class="text-red-500 font-mono break-all">{{ secret }}</span>
            <span v-else class="text-gray-300">加载中...</span>
          </div>
          <div class="col-span-2"><span class="text-gray-500">描述：</span>{{ data.description || '-' }}</div>
        </div>
      </ElCard>

      <!-- 历史流量 -->
      <ElCard shadow="never">
        <template #header>
          <span class="font-bold text-blue-600">历史流量 (24小时)</span>
        </template>
        <div ref="chartRef" class="w-full h-[350px]"></div>
      </ElCard>
    </div>
  </ElDialog>
</template>

<script setup lang="ts">
import { ref, watch, onUnmounted, nextTick } from 'vue'
import * as echarts from 'echarts'
import { getSecret, getNodeHistoryTraffic } from '@/api/node'

const props = defineProps<{
  modelValue: boolean
  data: any
}>()

const emit = defineEmits(['update:modelValue'])

const visible = ref(false)
const secret = ref('')
const chartRef = ref<HTMLElement>()
let chart: echarts.ECharts | null = null

watch(() => props.modelValue, (val) => {
  visible.value = val
  if (val) {
    fetchSecret()
    nextTick(() => {
      initChart()
      loadData()
    })
  } else {
    disposeChart()
    secret.value = ''
  }
})

const handleClose = () => {
  emit('update:modelValue', false)
}

const fetchSecret = async () => {
  try {
    const res = await getSecret(props.data.id) as any
    secret.value = res.secret
  } catch (e) {
    console.error(e)
    secret.value = '获取失败'
  }
}

const initChart = () => {
  if (chartRef.value) {
    chart = echarts.init(chartRef.value)
  }
  window.addEventListener('resize', handleResize)
}

const handleResize = () => {
  chart?.resize()
}

const disposeChart = () => {
  window.removeEventListener('resize', handleResize)
  chart?.dispose()
  chart = null
}

const loadData = async () => {
  if (!chart) return
  chart.showLoading()
  try {
    const res = await getNodeHistoryTraffic(props.data.id) as any
    chart.hideLoading()
    
    const hours: string[] = []
    const dataIn: string[] = []
    const dataOut: string[] = []

    if (Array.isArray(res)) {
      res.forEach((item: any) => {
        hours.push(item.time)
        // API returns bytes
        dataIn.push((item.in / 1024 / 1024).toFixed(2))
        dataOut.push((item.out / 1024 / 1024).toFixed(2))
      })
    }

    renderChart(chart, hours, dataIn, dataOut, '流量 (MB)', '#10b981', '#3b82f6')
  } catch (e) {
    console.error(e)
    chart?.hideLoading()
  }
}

const renderChart = (chartInstance: echarts.ECharts, xData: string[], yIn: any[], yOut: any[], yName: string, color1: string, color2: string) => {
  let unit = ''
  const match = yName.match(/\((.+?)\)/)
  if (match && match[1]) unit = match[1]
  
  const option = {
    tooltip: { 
        trigger: 'axis',
        formatter: function (params: any) {
            let result = `<div class="font-bold mb-1">${params[0].name}</div>`
            params.forEach(function (item: any) {
                result += `<div style="display:flex;justify-content:space-between;gap:10px;">
                    <span>${item.marker} ${item.seriesName}</span>
                    <span style="font-weight:bold">${item.value} ${unit}</span>
                </div>`
            })
            return result
        }
    },
    legend: { data: ['入站流量', '出站流量'], bottom: 0 },
    grid: { left: '3%', right: '4%', bottom: '10%', top: '15%', containLabel: true },
    xAxis: { 
        type: 'category', 
        boundaryGap: false, 
        data: xData,
        axisLine: { lineStyle: { color: '#e2e8f0' } }
    },
    yAxis: { 
        type: 'value', 
        name: yName,
        splitLine: { lineStyle: { type: 'dashed', color: '#f1f5f9' } }
    },
    series: [
        {
            name: '入站流量',
            type: 'line',
            smooth: true,
            showSymbol: false,
            areaStyle: { opacity: 0.1, color: color1 },
            itemStyle: { color: color1 },
            data: yIn
        },
        {
            name: '出站流量',
            type: 'line',
            smooth: true,
            showSymbol: false,
            areaStyle: { opacity: 0.1, color: color2 },
            itemStyle: { color: color2 },
            data: yOut
        }
    ]
  }
  chartInstance.setOption(option)
}

onUnmounted(() => {
  disposeChart()
})
</script>