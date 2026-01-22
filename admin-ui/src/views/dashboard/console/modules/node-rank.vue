<template>
  <div class="glass-card h-full p-6">
    <div class="flex items-center justify-between mb-6">
      <h4 class="text-lg font-bold text-gray-800 dark:text-white">节点负载排名</h4>
      <div class="p-2 bg-emerald-50 dark:bg-emerald-900/20 rounded-lg">
        <Icon icon="ri:server-line" class="text-emerald-500 text-xl" />
      </div>
    </div>
    <div class="overflow-x-auto">
      <table class="w-full text-left text-sm">
        <thead>
          <tr class="text-gray-400 border-b border-gray-100 dark:border-gray-700/50">
            <th class="px-4 py-3 font-medium w-20">排名</th>
            <th class="px-4 py-3 font-medium">节点名称</th>
            <th class="px-4 py-3 font-medium">供应商</th>
            <th class="px-4 py-3 font-medium">区域</th>
            <th class="px-4 py-3 font-medium text-center">隧道数</th>
            <th class="px-4 py-3 font-medium w-48">负载评分</th>
            <th class="px-4 py-3 font-medium text-right">状态</th>
          </tr>
        </thead>
        <tbody class="divide-y divide-gray-50 dark:divide-gray-800">
          <tr v-for="(item, index) in list" :key="index" class="group hover:bg-gray-50 dark:hover:bg-white/5 transition-colors">
            <td class="px-4 py-4">
               <div 
                class="size-6 rounded-md flex items-center justify-center text-xs font-bold transition-transform group-hover:scale-110"
                :class="getRankClass(index)"
              >
                {{ index + 1 }}
              </div>
            </td>
            <td class="px-4 py-4">
              <span class="font-bold text-gray-700 dark:text-gray-200">{{ item.name }}</span>
            </td>
            <td class="px-4 py-4">
               <span class="text-gray-500">{{ getProviderName(item.provider || '') }}</span>
            </td>
            <td class="px-4 py-4">
              <span class="px-2.5 py-1 rounded-md bg-blue-50 dark:bg-blue-900/30 text-blue-600 dark:text-blue-400 text-xs font-medium">
                {{ item.region || '未知' }}
              </span>
            </td>
            <td class="px-4 py-4 text-center font-mono text-gray-600 dark:text-gray-400">{{ item.tunnel_count }}</td>
            <td class="px-4 py-4">
              <div class="flex items-center gap-3">
                <div class="flex-1 h-2 bg-gray-100 dark:bg-gray-700 rounded-full overflow-hidden">
                  <div 
                    class="h-full rounded-full transition-all duration-500"
                    :class="getLoadColor(item.load)"
                    :style="{ width: item.load + '%' }"
                  ></div>
                </div>
                <span class="text-xs font-medium w-8 text-right" :class="getLoadTextClass(item.load)">{{ item.load }}%</span>
              </div>
            </td>
            <td class="px-4 py-4 text-right">
              <span class="inline-flex items-center gap-1.5 px-2.5 py-1 rounded-full text-xs font-medium"
                :class="item.status === 'online' ? 'bg-emerald-50 dark:bg-emerald-900/30 text-emerald-600 dark:text-emerald-400' : 'bg-red-50 dark:bg-red-900/30 text-red-600 dark:text-red-400'">
                <span class="w-1.5 h-1.5 rounded-full" :class="item.status === 'online' ? 'bg-emerald-500' : 'bg-red-500'"></span>
                {{ item.status === 'online' ? '正常' : '离线' }}
              </span>
            </td>
          </tr>
          <tr v-if="list.length === 0">
             <td colspan="7" class="px-4 py-12 text-center text-gray-400">
               <div class="flex flex-col items-center">
                 <Icon icon="ri:inbox-line" class="text-4xl mb-2 opacity-50" />
                 <span>暂无节点数据</span>
               </div>
             </td>
          </tr>
        </tbody>
      </table>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { DashboardStats } from '@/api/dashboard'
import { Icon } from '@iconify/vue'

const props = defineProps<{
  stats: DashboardStats | null
}>()

const list = computed(() => {
  return (props.stats?.nodes.ranking || []).map((item: any) => ({
    ...item,
    provider: item.provider || '',
    region: item.region || '',
    tunnel_count: item.tunnel_count || 0
  }))
})

const getRankClass = (index: number) => {
  switch(index) {
    case 0: return 'bg-yellow-100 text-yellow-600 dark:bg-yellow-500/20 dark:text-yellow-400'
    case 1: return 'bg-gray-200 text-gray-600 dark:bg-gray-500/20 dark:text-gray-300'
    case 2: return 'bg-orange-100 text-orange-600 dark:bg-orange-500/20 dark:text-orange-400'
    default: return 'bg-gray-50 text-gray-400 dark:bg-gray-800 dark:text-gray-500'
  }
}

const getLoadColor = (load: number) => {
  if (load < 50) return 'bg-emerald-500'
  if (load < 80) return 'bg-yellow-500'
  return 'bg-red-500'
}

const getProviderName = (provider: string) => {
  const map: Record<string, string> = {
    'aliyun': '阿里云',
    'tencent': '腾讯云',
    'huawei': '华为云',
    'aws': 'AWS',
    'google': 'Google Cloud',
    'azure': 'Azure',
    'digitalocean': 'DigitalOcean',
    'volcengine': '火山引擎',
    'ucloud': 'UCloud',
    'qiniu': '七牛云'
  }
  return map[provider.toLowerCase()] || provider
}

const getLoadTextClass = (load: number) => {
  if (load < 50) return 'text-emerald-500'
  if (load < 80) return 'text-yellow-500'
  return 'text-red-500'
}
</script>