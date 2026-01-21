<template>
  <div class="art-card h-full p-5 mb-5 max-sm:mb-4">
    <div class="art-card-header mb-4">
      <div class="title">
        <h4>节点负载排名</h4>
      </div>
    </div>
    <div class="overflow-x-auto">
      <table class="w-full text-left text-sm text-gray-600">
        <thead class="bg-gray-50 text-gray-500 uppercase font-medium">
          <tr>
            <th class="px-4 py-3 rounded-l-lg">排名</th>
            <th class="px-4 py-3">节点名称</th>
            <th class="px-4 py-3">区域</th>
            <th class="px-4 py-3">隧道数</th>
            <th class="px-4 py-3 rounded-r-lg">状态</th>
          </tr>
        </thead>
        <tbody class="divide-y divide-gray-100">
          <tr v-for="(item, index) in list" :key="index" class="hover:bg-gray-50 transition-colors">
            <td class="px-4 py-3 font-medium">{{ index + 1 }}</td>
            <td class="px-4 py-3 font-bold text-gray-800">{{ item.name }}</td>
            <td class="px-4 py-3">
              <span class="px-2 py-0.5 rounded bg-blue-50 text-blue-600 text-xs">{{ item.region || '未知' }}</span>
            </td>
            <td class="px-4 py-3 font-mono">{{ item.tunnel_count }}</td>
            <td class="px-4 py-3">
              <span class="flex items-center gap-1.5">
                <span class="w-2 h-2 rounded-full" :class="item.status === 'online' ? 'bg-emerald-500' : 'bg-red-500'"></span>
                {{ item.status === 'online' ? '正常' : '离线' }}
              </span>
            </td>
          </tr>
          <tr v-if="list.length === 0">
             <td colspan="5" class="px-4 py-8 text-center text-gray-400">暂无节点数据</td>
          </tr>
        </tbody>
      </table>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { DashboardStats } from '@/api/dashboard'

const props = defineProps<{
  stats: DashboardStats | null
}>()

const list = computed(() => {
  return props.stats?.nodes.ranking || []
})
</script>