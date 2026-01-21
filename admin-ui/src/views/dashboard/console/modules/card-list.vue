<template>
  <ElRow :gutter="20" class="flex">
    <ElCol v-for="(item, index) in dataList" :key="index" :sm="12" :md="6" :lg="6">
      <div class="art-card relative flex flex-col justify-center h-35 px-5 mb-5 max-sm:mb-4">
        <span class="text-g-700 text-sm">{{ item.des }}</span>
        <div class="flex items-end gap-2 mt-2">
           <ArtCountTo class="text-[26px] font-medium" :target="item.num" :duration="1300" />
           <span v-if="item.unit" class="text-sm text-g-500 mb-1.5">{{ item.unit }}</span>
        </div>
        
        <div class="flex-c mt-1" v-if="item.sub">
          <span class="text-xs text-g-600">{{ item.sub.label }}</span>
          <span
            class="ml-1 text-xs font-semibold"
            :class="item.sub.type === 'success' ? 'text-success' : 'text-danger'"
          >
            {{ item.sub.value }}
          </span>
        </div>
        <div
          class="absolute top-0 bottom-0 right-5 m-auto size-12.5 rounded-xl flex-cc bg-theme/10"
        >
          <ArtSvgIcon :icon="item.icon" class="text-xl text-theme" />
        </div>
      </div>
    </ElCol>
  </ElRow>
</template>

<script setup lang="ts">
import { DashboardStats } from '@/api/dashboard'

const props = defineProps<{
  stats: DashboardStats | null
}>()

interface CardDataItem {
  des: string
  icon: string
  num: number
  unit?: string
  sub?: {
    label: string
    value: string | number
    type: 'success' | 'danger'
  }
}

const dataList = computed<CardDataItem[]>(() => {
  if (!props.stats) return []
  
  const { tunnels, nodes, users, traffic } = props.stats

  // Format traffic
  let trafficVal = traffic.total_in + traffic.total_out
  let trafficUnit = 'B'
  if (trafficVal > 1024 * 1024 * 1024) {
    trafficVal = parseFloat((trafficVal / 1024 / 1024 / 1024).toFixed(2))
    trafficUnit = 'GB'
  } else if (trafficVal > 1024 * 1024) {
    trafficVal = parseFloat((trafficVal / 1024 / 1024).toFixed(2))
    trafficUnit = 'MB'
  }

  return [
    {
      des: '隧道总数',
      icon: 'ri:share-forward-line',
      num: tunnels.total,
      sub: {
        label: '活跃隧道',
        value: tunnels.active,
        type: 'success'
      }
    },
    {
      des: '节点概况',
      icon: 'ri:server-line',
      num: nodes.stats.total,
      sub: {
        label: '在线节点',
        value: nodes.stats.online,
        type: 'success'
      }
    },
    {
      des: '注册用户',
      icon: 'ri:user-3-line',
      num: users.total,
      sub: {
        label: '今日新增',
        value: `+${users.new_today}`,
        type: 'success'
      }
    },
    {
      des: '今日总流量',
      icon: 'ri:exchange-dollar-line',
      num: trafficVal,
      unit: trafficUnit,
      sub: {
        label: '较昨日',
        value: (traffic.comparison.growth >= 0 ? '+' : '') + traffic.comparison.growth.toFixed(1) + '%',
        type: traffic.comparison.growth >= 0 ? 'success' : 'danger'
      }
    }
  ]
})
</script>