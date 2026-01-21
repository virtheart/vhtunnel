<template>
  <ElDialog
    v-model="visible"
    title="隧道监控"
    width="1200px"
    append-to-body
    :before-close="handleClose"
  >
    <div class="monitor-container flex h-full">
      <!-- 左侧详情 -->
      <div class="w-1/4 border-r pr-4 flex flex-col gap-4">
        <ElCard shadow="never" class="info-card">
          <template #header>
            <div class="flex items-center gap-2">
              <i class="el-icon-info"></i>
              <span class="font-bold">隧道信息</span>
            </div>
          </template>
          <div class="flex flex-col gap-3 text-sm">
            <div class="flex justify-between">
              <span class="text-gray-500">隧道名称</span>
              <span class="font-medium">{{ data.name }}</span>
            </div>
            <div class="flex justify-between">
              <span class="text-gray-500">协议类型</span>
              <ElTag size="small" :type="getTypeTag(data.type)">{{ data.type }}</ElTag>
            </div>
            <div class="flex justify-between">
              <span class="text-gray-500">运行状态</span>
              <ElTag size="small" :type="data.status === 'active' ? 'success' : 'danger'">
                {{ data.status === 'active' ? '启用' : '禁用' }}
              </ElTag>
            </div>
            <div class="flex justify-between">
              <span class="text-gray-500">在线状态</span>
              <ElTag size="small" :type="data.is_online ? 'success' : 'info'">
                {{ data.is_online ? '在线' : '离线' }}
              </ElTag>
            </div>
            <div class="flex justify-between">
              <span class="text-gray-500">所属节点</span>
              <span>{{ data.server_node?.name || '-' }}</span>
            </div>
             <div class="flex justify-between">
              <span class="text-gray-500">节点地址</span>
              <span>{{ data.server_node?.address || '-' }}</span>
            </div>
            <div class="flex justify-between">
              <span class="text-gray-500">本地端口</span>
              <span>{{ data.local_port }}</span>
            </div>
            <div class="flex justify-between">
              <span class="text-gray-500">远程端口/域名</span>
              <span>{{ data.type === 'http' ? data.domain : data.remote_port }}</span>
            </div>
            <div class="flex justify-between">
              <span class="text-gray-500">创建时间</span>
              <span>{{ new Date(data.created_at).toLocaleString() }}</span>
            </div>
          </div>
        </ElCard>
      </div>

      <!-- 右侧图表 -->
      <div class="w-3/4 pl-4 flex flex-col gap-4 h-full overflow-hidden">
        <ElCard shadow="never" class="chart-card flex-1 flex flex-col">
          <template #header>
            <div class="flex items-center justify-between">
              <span class="font-bold text-emerald-600">实时流量监控</span>
              <ElTag size="small" type="success" effect="plain">3秒刷新</ElTag>
            </div>
          </template>
          <div ref="liveChartRef" class="w-full h-full min-h-[300px]"></div>
        </ElCard>

        <ElCard shadow="never" class="chart-card flex-1 flex flex-col">
          <template #header>
             <span class="font-bold text-blue-600">历史流量 (24小时)</span>
          </template>
          <div ref="historyChartRef" class="w-full h-full min-h-[300px]"></div>
        </ElCard>
      </div>
    </div>
  </ElDialog>
</template>

<script setup lang="ts">
import { ref, watch, onUnmounted, nextTick } from 'vue'
import * as echarts from 'echarts'
import { getTunnelLiveTraffic, getTunnelHistoryTraffic } from '@/api/tunnel'
import { ElMessage } from 'element-plus'

const props = defineProps<{
  modelValue: boolean
  data: any
}>()

const emit = defineEmits(['update:modelValue'])

const visible = ref(false)
const liveChartRef = ref<HTMLElement>()
const historyChartRef = ref<HTMLElement>()
let liveChart: echarts.ECharts | null = null
let historyChart: echarts.ECharts | null = null
let timer: any = null

watch(() => props.modelValue, (val) => {
  visible.value = val
  if (val) {
    nextTick(() => {
      initCharts()
      loadData()
      startTimer()
    })
  } else {
    stopTimer()
    disposeCharts()
  }
})

const handleClose = () => {
  emit('update:modelValue', false)
}

const getTypeTag = (type: string) => {
  const map: any = { tcp: 'primary', udp: 'warning', http: 'success' }
  return map[type] || 'info'
}

const initCharts = () => {
  if (liveChartRef.value) {
    liveChart = echarts.init(liveChartRef.value)
  }
  if (historyChartRef.value) {
    historyChart = echarts.init(historyChartRef.value)
  }
  window.addEventListener('resize', handleResize)
}

const handleResize = () => {
  liveChart?.resize()
  historyChart?.resize()
}

const disposeCharts = () => {
  window.removeEventListener('resize', handleResize)
  liveChart?.dispose()
  historyChart?.dispose()
  liveChart = null
  historyChart = null
}

const startTimer = () => {
  stopTimer()
  timer = setInterval(loadLive, 3000)
}

const stopTimer = () => {
  if (timer) {
    clearInterval(timer)
    timer = null
  }
}

const loadData = () => {
  loadLive()
  loadHistory()
}

const loadLive = async () => {
  if (!liveChart) return
  try {
    const res = await getTunnelLiveTraffic(props.data.id) as any
    // assuming res is array of {time, in, out}
    // Transform data
    const times: string[] = []
    const rawIn: number[] = []
    const rawOut: number[] = []
    
    if (Array.isArray(res)) {
       res.forEach((item: any) => {
          const d = new Date(item.time * 1000)
          const h = d.getHours().toString().padStart(2, '0')
          const m = d.getMinutes().toString().padStart(2, '0')
          const s = d.getSeconds().toString().padStart(2, '0')
          times.push(`${h}:${m}:${s}`)
          rawIn.push(item.in)
          rawOut.push(item.out)
       })
    }

    const maxVal = Math.max(...rawIn, ...rawOut, 0)
    let unit = 'KB/s'
    let divisor = 1024
    if (maxVal > 1024 * 1024) {
        unit = 'MB/s'
        divisor = 1024 * 1024
    }

    const displayIn = rawIn.map(v => (v / divisor).toFixed(2))
    const displayOut = rawOut.map(v => (v / divisor).toFixed(2))

    renderChart(liveChart, times, displayIn, displayOut, `流量 (${unit})`, '#10b981', '#3b82f6')
  } catch (e) {
    console.error(e)
  }
}

const loadHistory = async () => {
  if (!historyChart) return
  historyChart.showLoading()
  try {
    const res = await getTunnelHistoryTraffic(props.data.id) as any
    historyChart.hideLoading()
    
    const hours: string[] = []
    const dataIn: string[] = []
    const dataOut: string[] = []

    if (Array.isArray(res)) {
      res.forEach((item: any) => {
        const d = new Date(item.start_time)
        hours.push(`${d.getHours()}:00`)
        dataIn.push((item.bytes_in / 1024 / 1024).toFixed(2))
        dataOut.push((item.bytes_out / 1024 / 1024).toFixed(2))
      })
    }

    renderChart(historyChart, hours, dataIn, dataOut, '流量 (MB)', '#8b5cf6', '#a78bfa')
  } catch (e) {
    console.error(e)
    historyChart?.hideLoading()
  }
}

const renderChart = (chart: echarts.ECharts, xData: string[], yIn: any[], yOut: any[], yName: string, color1: string, color2: string) => {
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
  chart.setOption(option)
}

onUnmounted(() => {
  stopTimer()
  disposeCharts()
})
</script>

<style scoped>
.monitor-container {
  height: 600px;
}
.chart-card {
  display: flex;
  flex-direction: column;
}
:deep(.el-card__body) {
  flex: 1;
  padding: 10px;
  position: relative;
}
</style>