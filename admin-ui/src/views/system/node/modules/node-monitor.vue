<template>
  <ElDialog
    v-model="visible"
    title="节点监控与详情"
    width="1100px"
    append-to-body
    :before-close="handleClose"
    top="5vh"
  >
    <div class="flex gap-4 items-start">
      <!-- 节点详情 (左侧) -->
      <div class="w-[320px] flex-shrink-0">
        <ElCard shadow="never">
          <template #header>
            <div class="flex items-center justify-between">
              <span class="font-bold">节点信息</span>
              <ElTag :type="data.status === 'online' ? 'success' : 'info'">{{ data.status === 'online' ? '在线' : '离线' }}</ElTag>
            </div>
          </template>
          <div class="grid grid-cols-1 gap-4 text-sm">
            <div><span class="text-gray-500">节点名称：</span><br>{{ data.name }}</div>
            <div><span class="text-gray-500">IP地址：</span><br>{{ data.ip }}</div>
            <div><span class="text-gray-500">绑定端口：</span><br>{{ data.bind_port }}</div>
            <div><span class="text-gray-500">区域：</span><br>{{ data.region || '-' }}</div>
            <div><span class="text-gray-500">供应商：</span><br>{{ PROVIDER_MAP[data.provider] || data.provider || '-' }}</div>
            <div>
              <span class="text-gray-500">Secret：</span><br>
              <span v-if="secret" class="text-red-500 font-mono break-all">{{ secret }}</span>
              <span v-else class="text-gray-300">加载中...</span>
            </div>
            <div><span class="text-gray-500">描述：</span><br>{{ data.description || '-' }}</div>
          </div>
        </ElCard>
      </div>

      <!-- 图表区域 (右侧) -->
      <div class="flex-1 flex flex-col gap-4 min-w-0">
        <!-- 历史流量 -->
        <ElCard shadow="never">
          <template #header>
            <span class="font-bold text-blue-600">历史流量 (24小时)</span>
          </template>
          <div ref="chartRef" class="w-full h-[300px]"></div>
        </ElCard>

        <!-- 并发监控 -->
        <ElCard shadow="never">
          <template #header>
            <span class="font-bold text-purple-600">并发连接 (近1小时)</span>
          </template>
          <div ref="connChartRef" class="w-full h-[300px]"></div>
        </ElCard>
      </div>
    </div>
  </ElDialog>
</template>

<script setup lang="ts">
import { ref, watch, onUnmounted, nextTick } from 'vue'
import * as echarts from 'echarts'
import { getSecret, getNodeHistoryTraffic, getNodeMetricsHistory } from '@/api/node'

const props = defineProps<{
  modelValue: boolean
  data: any
}>()

const emit = defineEmits(['update:modelValue'])

const visible = ref(false)
const secret = ref('')
const chartRef = ref<HTMLElement>()
const connChartRef = ref<HTMLElement>()
let chart: echarts.ECharts | null = null
let connChart: echarts.ECharts | null = null

const PROVIDER_MAP: Record<string, string> = {
  aliyun: '阿里云',
  tencent: '腾讯云',
  volcengine: '火山引擎',
  huawei: '华为云',
  aws: 'AWS',
  azure: 'Azure',
  gcp: 'Google Cloud',
  other: '其他'
}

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
  if (connChartRef.value) {
    connChart = echarts.init(connChartRef.value)
  }
  window.addEventListener('resize', handleResize)
}

const handleResize = () => {
  chart?.resize()
  connChart?.resize()
}

const disposeChart = () => {
  window.removeEventListener('resize', handleResize)
  chart?.dispose()
  connChart?.dispose()
  chart = null
  connChart = null
}

const loadData = async () => {
  loadTrafficData()
  loadMetricsData()
}

const loadTrafficData = async () => {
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

const loadMetricsData = async () => {
  if (!connChart) return
  connChart.showLoading()
  try {
    const res = await getNodeMetricsHistory(props.data.id) as any
    connChart.hideLoading()
    
    const times: string[] = []
    const dataConn: number[] = []

    if (Array.isArray(res)) {
      res.forEach((item: any) => {
        // Parse ISO string and format to HH:mm
        const date = new Date(item.time)
        const timeStr = `${date.getHours().toString().padStart(2, '0')}:${date.getMinutes().toString().padStart(2, '0')}`
        times.push(timeStr)
        dataConn.push(item.conn_count)
      })
    }

    renderConnChart(connChart, times, dataConn, '并发连接数', '#8b5cf6')
  } catch (e) {
    console.error(e)
    connChart?.hideLoading()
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

const renderConnChart = (chartInstance: echarts.ECharts, xData: string[], yData: any[], yName: string, color: string) => {
  const option = {
    tooltip: { 
        trigger: 'axis',
        formatter: function (params: any) {
            let result = `<div class="font-bold mb-1">${params[0].name}</div>`
            params.forEach(function (item: any) {
                result += `<div style="display:flex;justify-content:space-between;gap:10px;">
                    <span>${item.marker} ${item.seriesName}</span>
                    <span style="font-weight:bold">${item.value}</span>
                </div>`
            })
            return result
        }
    },
    legend: { data: [yName], bottom: 0 },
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
        splitLine: { lineStyle: { type: 'dashed', color: '#f1f5f9' } },
        minInterval: 1
    },
    series: [
        {
            name: yName,
            type: 'line',
            smooth: true,
            showSymbol: false,
            areaStyle: { opacity: 0.1, color: color },
            itemStyle: { color: color },
            data: yData
        }
    ]
  }
  chartInstance.setOption(option)
}

onUnmounted(() => {
  disposeChart()
})
</script>