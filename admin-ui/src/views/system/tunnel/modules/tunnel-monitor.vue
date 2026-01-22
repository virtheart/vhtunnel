<template>
  <ElDialog
    v-model="visible"
    title="隧道监控"
    width="1200px"
    append-to-body
    :before-close="handleClose"
  >
    <div class="monitor-container flex h-full gap-4">
      <!-- 左侧详情 -->
      <div class="w-80 flex-shrink-0 flex flex-col gap-4">
        <ElCard shadow="hover" class="info-card h-full border-0 bg-slate-50/50">
          <template #header>
            <div class="flex items-center gap-2 text-slate-700">
              <div class="p-1.5 rounded-lg bg-blue-50 text-blue-500">
                <i class="el-icon-info text-lg"></i>
              </div>
              <span class="font-bold text-base">隧道信息</span>
            </div>
          </template>
          <div class="flex flex-col gap-4 text-sm px-1">
            <div class="info-item">
              <span class="label">隧道名称</span>
              <span class="value font-bold text-slate-700 text-base">{{ data.name }}</span>
            </div>
            <div class="info-item">
              <span class="label">协议类型</span>
              <ElTag size="default" effect="light" :type="getTypeTag(data.type)" class="font-medium uppercase tracking-wide">{{ data.type }}</ElTag>
            </div>
            <div class="info-item">
              <span class="label">运行状态</span>
              <ElTag size="default" effect="light" :type="data.status === 'active' ? 'success' : 'danger'">
                {{ data.status === 'active' ? '启用' : '禁用' }}
              </ElTag>
            </div>
            <div class="info-item">
              <span class="label">在线状态</span>
              <div class="flex items-center gap-2">
                <span class="relative flex h-2.5 w-2.5">
                  <span v-if="data.is_online" class="animate-ping absolute inline-flex h-full w-full rounded-full bg-emerald-400 opacity-75"></span>
                  <span class="relative inline-flex rounded-full h-2.5 w-2.5" :class="data.is_online ? 'bg-emerald-500' : 'bg-slate-400'"></span>
                </span>
                <span :class="data.is_online ? 'text-emerald-600 font-medium' : 'text-slate-500'">{{ data.is_online ? '在线' : '离线' }}</span>
              </div>
            </div>
            
            <div class="h-px bg-slate-200 my-1"></div>

            <div class="info-item">
              <span class="label">所属节点</span>
              <span class="value text-slate-700">{{ data.server_node?.name || '-' }}</span>
            </div>
             <div class="info-item">
              <span class="label">节点地址</span>
              <span class="value font-mono text-xs bg-slate-100 px-2 py-0.5 rounded text-slate-600">{{ data.server_node?.ip || '-' }}</span>
            </div>
            <div class="info-item">
              <span class="label">节点区域</span>
              <span class="value text-slate-700">{{ data.server_node?.region || '-' }}</span>
            </div>
            <div class="info-item">
              <span class="label">供应商</span>
              <span class="value text-slate-700">{{ PROVIDER_MAP[data.server_node?.provider] || data.server_node?.provider || '-' }}</span>
            </div>

            <div class="h-px bg-slate-200 my-1"></div>

            <div class="info-item">
              <span class="label">本地地址</span>
              <span class="value font-mono text-slate-700">{{ data.local_ip }}:{{ data.local_port }}</span>
            </div>
            <div class="info-item">
              <span class="label">远程访问</span>
              <span class="value font-mono text-blue-600 bg-blue-50 px-2 py-0.5 rounded text-xs break-all">
                {{ data.type === 'http' ? data.domain : (data.server_node?.ip + ':' + data.remote_port) }}
              </span>
            </div>
            <div class="info-item">
              <span class="label">创建时间</span>
              <span class="value text-xs text-slate-500">{{ new Date(data.created_at).toLocaleString() }}</span>
            </div>
          </div>
        </ElCard>
      </div>

      <!-- 右侧图表 -->
      <div class="flex-1 flex flex-col gap-4 h-full overflow-hidden">
        <ElCard shadow="hover" class="chart-card flex-1 flex flex-col border-0">
          <template #header>
            <div class="flex items-center justify-between">
              <div class="flex items-center gap-2">
                <div class="w-1 h-4 bg-emerald-500 rounded-full"></div>
                <span class="font-bold text-slate-700">实时流量监控</span>
              </div>
              <ElTag size="small" type="success" effect="plain" class="animate-pulse">实时更新</ElTag>
            </div>
          </template>
          <div ref="liveChartRef" class="w-full h-full min-h-[300px]"></div>
        </ElCard>

        <ElCard shadow="hover" class="chart-card flex-1 flex flex-col border-0">
          <template #header>
             <div class="flex items-center gap-2">
                <div class="w-1 h-4 bg-blue-500 rounded-full"></div>
                <span class="font-bold text-slate-700">历史流量 (24小时)</span>
              </div>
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

    renderChart(historyChart, hours, dataIn, dataOut, '流量 (MB)', '#10b981', '#3b82f6')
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
  height: 800px;
}
.info-item {
  display: flex;
  justify-content: space-between;
  align-items: center;
}
.label {
  color: #64748b;
  font-weight: 500;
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