<template>
  <div class="flex items-center justify-between mb-6">
    <div class="flex items-center">
      <div class="mr-4 hidden md:block">
        <el-avatar :size="64" :src="userStore.userInfo.avatar || 'https://cube.elemecdn.com/3/7c/3ea6beec64369c2642b92c6726f1epng.png'" class="border-4 border-white dark:border-gray-700 shadow-lg" />
      </div>
      <div>
        <h1 class="text-2xl font-bold text-gray-800 dark:text-white mb-1">
          {{ greeting }}，{{ userStore.userInfo.username || '管理员' }}
          <span class="text-2xl ml-1">👋</span>
        </h1>
        <p class="text-gray-500 dark:text-gray-400 text-sm">
          今天是 {{ currentDate }}，准备好开始一天的工作了吗？
        </p>
      </div>
    </div>
    
    <div class="flex items-center gap-3">
      <el-radio-group v-model="timeRange" size="small" class="glass-effect">
        <el-radio-button label="24H">近24小时</el-radio-button>
        <el-radio-button label="7D" disabled>近7天</el-radio-button>
        <el-radio-button label="30D" disabled>近30天</el-radio-button>
      </el-radio-group>
      
      <el-button circle class="glass-effect" @click="$emit('refresh')">
        <template #icon>
          <Icon icon="ri:refresh-line" />
        </template>
      </el-button>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, ref } from 'vue'
import { useUserStore } from '@/store/modules/user'
import { Icon } from '@iconify/vue'
import dayjs from 'dayjs'

const userStore = useUserStore()
const timeRange = ref('24H')

const greeting = computed(() => {
  const hour = new Date().getHours()
  if (hour < 6) return '凌晨好'
  if (hour < 9) return '早上好'
  if (hour < 12) return '上午好'
  if (hour < 14) return '中午好'
  if (hour < 17) return '下午好'
  if (hour < 19) return '傍晚好'
  return '晚上好'
})

const currentDate = computed(() => {
  return dayjs().format('YYYY年MM月DD日 dddd')
})

defineEmits(['refresh'])
</script>

<style scoped>
.glass-effect {
  --el-button-bg-color: rgba(255, 255, 255, 0.5);
  --el-button-border-color: rgba(255, 255, 255, 0.3);
  --el-fill-color-blank: rgba(255, 255, 255, 0.5);
  
  .dark & {
    --el-button-bg-color: rgba(0, 0, 0, 0.2);
    --el-button-border-color: rgba(255, 255, 255, 0.1);
    --el-fill-color-blank: rgba(0, 0, 0, 0.2);
  }
}
</style>