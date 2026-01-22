<template>
  <ElRow :gutter="24">
    <ElCol v-for="(item, index) in dataList" :key="index" :xs="24" :sm="12" :md="6" :lg="6" class="mb-6 lg:mb-0">
      <div class="glass-card relative flex flex-col justify-between h-40 p-6 overflow-hidden group cursor-pointer">
        <!-- Background Decor -->
        <div class="absolute -right-6 -top-6 size-24 rounded-full opacity-10 transition-transform duration-500 group-hover:scale-150" :class="item.colorBg"></div>
        
        <div class="flex justify-between items-start z-10">
          <div>
            <p class="text-gray-500 dark:text-gray-400 text-sm font-medium mb-1">{{ item.title }}</p>
            <div class="flex items-baseline gap-2">
              <ArtCountTo class="text-3xl font-bold text-gray-800 dark:text-white" :target="item.num" :decimals="item.decimals || 0" :duration="2000" />
              <span v-if="item.unit" class="text-sm text-gray-500 font-medium">{{ item.unit }}</span>
            </div>
          </div>
          <div class="size-12 rounded-xl flex items-center justify-center shadow-sm" :class="item.iconBg">
            <ArtSvgIcon :icon="item.icon" class="text-xl" :class="item.iconColor" />
          </div>
        </div>

        <div class="flex items-center justify-between mt-4 z-10">
          <div class="flex items-center gap-2 px-2 py-1 rounded-lg bg-gray-50 dark:bg-white/5">
             <span class="text-xs text-gray-500">{{ item.subLabel }}</span>
             <span class="text-xs font-bold" :class="item.subType === 'up' ? 'text-green-500' : 'text-red-500'">
               {{ item.subValue }}
             </span>
             <Icon :icon="item.subType === 'up' ? 'ri:arrow-up-line' : 'ri:arrow-down-line'" class="text-xs" :class="item.subType === 'up' ? 'text-green-500' : 'text-red-500'" />
          </div>
        </div>
      </div>
    </ElCol>
  </ElRow>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { DashboardStats } from '@/api/dashboard'
import { Icon } from '@iconify/vue'

const props = defineProps<{
  stats: DashboardStats | null
}>()

interface StatCardItem {
  title: string
  icon: string
  num: number
  unit?: string
  decimals?: number
  subLabel: string
  subValue: string
  subType: 'up' | 'down'
  iconBg: string
  iconColor: string
  colorBg: string
}

const dataList = computed<StatCardItem[]>(() => {
  if (!props.stats) return []
  
  const { tunnels, nodes, users, finance } = props.stats

  return [
    {
      title: '隧道总数',
      icon: 'ri:share-forward-line',
      num: tunnels.total,
      subLabel: '活跃隧道',
      subValue: tunnels.active.toString(),
      subType: 'up', // 活跃数通常是正向指标
      iconBg: 'bg-blue-50 dark:bg-blue-500/10',
      iconColor: 'text-blue-500',
      colorBg: 'bg-blue-500'
    },
    {
      title: '节点概况',
      icon: 'ri:server-line',
      num: nodes.stats.total,
      subLabel: '在线节点',
      subValue: nodes.stats.online.toString(),
      subType: 'up',
      iconBg: 'bg-purple-50 dark:bg-purple-500/10',
      iconColor: 'text-purple-500',
      colorBg: 'bg-purple-500'
    },
    {
      title: '注册用户',
      icon: 'ri:user-3-line',
      num: users.total,
      subLabel: '今日新增',
      subValue: `+${users.new_today}`,
      subType: users.new_today > 0 ? 'up' : 'down',
      iconBg: 'bg-cyan-50 dark:bg-cyan-500/10',
      iconColor: 'text-cyan-500',
      colorBg: 'bg-cyan-500'
    },
    {
      title: '今日营收',
      icon: 'ri:money-cny-circle-line',
      num: finance.order_stats.revenue_today / 100,
      unit: '元',
      decimals: 2,
      subLabel: '较昨日',
      subValue: `${Math.abs(finance.order_stats.revenue_growth).toFixed(1)}%`,
      subType: finance.order_stats.revenue_growth >= 0 ? 'up' : 'down',
      iconBg: 'bg-orange-50 dark:bg-orange-500/10',
      iconColor: 'text-orange-500',
      colorBg: 'bg-orange-500'
    }
  ]
})
</script>