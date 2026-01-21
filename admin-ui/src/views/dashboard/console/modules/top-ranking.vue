<template>
  <div class="art-card h-80 p-5 mb-5 max-sm:mb-4">
    <div class="art-card-header">
      <div class="title">
        <h4>{{ title }}</h4>
      </div>
    </div>
    <div class="h-full overflow-y-auto pb-8">
      <div v-for="(item, index) in list" :key="index" class="flex items-center justify-between py-3 border-b border-gray-100 last:border-0">
        <div class="flex items-center gap-3">
          <div 
            class="w-6 h-6 rounded-full flex items-center justify-center text-xs font-bold"
            :class="index < 3 ? 'bg-theme text-white' : 'bg-gray-100 text-gray-500'"
          >
            {{ index + 1 }}
          </div>
          <div class="flex flex-col">
            <span class="text-sm font-medium text-gray-700">{{ item.name }}</span>
            <span v-if="item.sub" class="text-xs text-gray-400">{{ item.sub }}</span>
          </div>
        </div>
        <div class="flex flex-col items-end">
          <span class="text-sm font-bold text-gray-700">{{ formatTraffic(item.value) }}</span>
          <div class="w-20 h-1.5 bg-gray-100 rounded-full mt-1 overflow-hidden">
             <div class="h-full bg-theme rounded-full" :style="{ width: getPercentage(item.value) + '%' }"></div>
          </div>
        </div>
      </div>
      <div v-if="list.length === 0" class="flex flex-col items-center justify-center h-40 text-gray-400">
        <i class="ri-inbox-line text-4xl mb-2"></i>
        <span class="text-sm">暂无数据</span>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'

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

const formatTraffic = (val: number) => {
  if (val > 1024 * 1024 * 1024) return (val / 1024 / 1024 / 1024).toFixed(2) + ' GB'
  if (val > 1024 * 1024) return (val / 1024 / 1024).toFixed(2) + ' MB'
  return (val / 1024).toFixed(2) + ' KB'
}
</script>