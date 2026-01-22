<template>
  <div class="glass-card h-80 p-6 flex flex-col">
    <div class="flex items-center justify-between mb-4 flex-shrink-0">
      <h4 class="text-lg font-bold text-gray-800 dark:text-white">{{ title }}</h4>
      <div class="p-2 bg-yellow-50 dark:bg-yellow-900/20 rounded-lg">
        <Icon icon="ri:trophy-line" class="text-yellow-500 text-xl" />
      </div>
    </div>
    <div class="flex-1 overflow-y-auto pr-2 custom-scrollbar">
      <div v-for="(item, index) in list" :key="index" class="flex items-center justify-between py-3 border-b border-gray-100 dark:border-gray-700/50 last:border-0 group">
        <div class="flex items-center gap-3 min-w-0">
          <div 
            class="w-6 h-6 rounded-full flex items-center justify-center text-xs font-bold transition-transform group-hover:scale-110"
            :class="getRankClass(index)"
          >
            {{ index + 1 }}
          </div>
          <div class="flex flex-col min-w-0">
            <span class="text-sm font-medium text-gray-700 dark:text-gray-200 truncate">{{ item.name }}</span>
            <span v-if="item.sub" class="text-xs text-gray-400 dark:text-gray-500 truncate">{{ item.sub }}</span>
          </div>
        </div>
        <div class="flex flex-col items-end flex-shrink-0 ml-4">
          <span class="text-sm font-bold text-gray-700 dark:text-gray-200">{{ formatTraffic(item.value) }}</span>
          <div class="w-20 h-1.5 bg-gray-100 dark:bg-gray-700 rounded-full mt-1 overflow-hidden">
             <div class="h-full rounded-full transition-all duration-1000 ease-out" 
                  :class="index < 3 ? 'bg-gradient-to-r from-yellow-400 to-orange-500' : 'bg-gray-400'"
                  :style="{ width: getPercentage(item.value) + '%' }"></div>
          </div>
        </div>
      </div>
      <div v-if="list.length === 0" class="flex flex-col items-center justify-center h-full text-gray-400">
        <Icon icon="ri:inbox-line" class="text-4xl mb-2 opacity-50" />
        <span class="text-sm">暂无数据</span>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { Icon } from '@iconify/vue'

const props = defineProps<{
  title: string
  data: any[]
  type: 'tunnel' | 'user'
}>()

const list = computed(() => {
  if (!props.data) return []
  return props.data.map((item: any) => ({
    name: props.type === 'tunnel' ? item.name : item.username,
    sub: props.type === 'tunnel' ? item.user : undefined,
    value: item.total
  }))
})

const maxValue = computed(() => {
  if (list.value.length === 0) return 0
  return Math.max(...list.value.map(i => i.value))
})

const getPercentage = (val: number) => {
  if (maxValue.value === 0) return 0
  return (val / maxValue.value) * 100
}

const getRankClass = (index: number) => {
  switch(index) {
    case 0: return 'bg-yellow-100 text-yellow-600 dark:bg-yellow-500/20 dark:text-yellow-400'
    case 1: return 'bg-gray-200 text-gray-600 dark:bg-gray-500/20 dark:text-gray-300'
    case 2: return 'bg-orange-100 text-orange-600 dark:bg-orange-500/20 dark:text-orange-400'
    default: return 'bg-gray-50 text-gray-400 dark:bg-gray-800 dark:text-gray-500'
  }
}

const formatTraffic = (val: number) => {
  if (val > 1024 * 1024 * 1024) return (val / 1024 / 1024 / 1024).toFixed(2) + ' GB'
  if (val > 1024 * 1024) return (val / 1024 / 1024).toFixed(2) + ' MB'
  return (val / 1024).toFixed(2) + ' KB'
}
</script>

<style scoped>
.custom-scrollbar::-webkit-scrollbar {
  width: 4px;
}
.custom-scrollbar::-webkit-scrollbar-track {
  background: transparent;
}
.custom-scrollbar::-webkit-scrollbar-thumb {
  background-color: rgba(156, 163, 175, 0.3);
  border-radius: 20px;
}
</style>