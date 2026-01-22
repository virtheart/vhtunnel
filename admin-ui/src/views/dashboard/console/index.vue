<template>
  <div class="console-dashboard p-4 md:p-6 min-h-screen bg-gray-50/50 dark:bg-gray-900/50 transition-colors duration-300">
    <!-- Header Section -->
    <DashboardHeader @refresh="fetchData" />

    <!-- Row 1: Key Metrics Cards -->
    <StatCards :stats="stats" class="mb-6" />

    <!-- Row 2: Financial & Growth Trends -->
    <ElRow :gutter="24" class="mb-6">
      <ElCol :xs="24" :lg="16" class="mb-6 lg:mb-0">
        <RevenueChart :stats="stats" />
      </ElCol>
      <ElCol :xs="24" :lg="8">
        <UserGrowthChart :stats="stats" />
      </ElCol>
    </ElRow>

    <!-- Row 3: Technical Deep Dive -->
    <ElRow :gutter="24" class="mb-6">
      <ElCol :xs="24" :lg="12" class="mb-6 lg:mb-0">
        <TrafficTrend :stats="stats" />
      </ElCol>
      <ElCol :xs="24" :lg="12">
        <ConcurrencyTrend :stats="stats" />
      </ElCol>
    </ElRow>

    <!-- Row 4: Distribution & Rankings -->
    <ElRow :gutter="24" class="mb-6">
      <ElCol :xs="24" :lg="8" class="mb-6 lg:mb-0">
        <PlanPie :stats="stats" />
      </ElCol>
      <ElCol :xs="24" :lg="8" class="mb-6 lg:mb-0">
        <ProtocolPie :stats="stats" />
      </ElCol>
      <ElCol :xs="24" :lg="8">
        <TopRanking title="流量消耗 Top 5 隧道" :data="stats?.traffic.top_tunnels || []" type="tunnel" />
      </ElCol>
    </ElRow>

    <!-- Row 5: Infrastructure Status -->
    <ElRow :gutter="24">
      <ElCol :span="24">
        <NodeRank :stats="stats" />
      </ElCol>
    </ElRow>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted, onUnmounted } from 'vue'
import { getDashboardStats, DashboardStats } from '@/api/dashboard'
import DashboardHeader from './modules/dashboard-header.vue'
import StatCards from './modules/stat-cards.vue'
import RevenueChart from './modules/revenue-chart.vue'
import UserGrowthChart from './modules/user-growth-chart.vue'
import TrafficTrend from './modules/traffic-trend.vue'
import ConcurrencyTrend from './modules/concurrency-trend.vue'
import PlanPie from './modules/plan-pie.vue'
import ProtocolPie from './modules/protocol-pie.vue'
import TopRanking from './modules/top-ranking.vue'
import NodeRank from './modules/node-rank.vue'

defineOptions({ name: 'Console' })

const stats = ref<DashboardStats | null>(null)
let timer: ReturnType<typeof setInterval> | null = null

const fetchData = async () => {
  try {
    const res = await getDashboardStats()
    stats.value = res as any
  } catch (e) {
    console.error(e)
  }
}

onMounted(() => {
  fetchData()
  timer = setInterval(fetchData, 5000)
})

onUnmounted(() => {
  if (timer) {
    clearInterval(timer)
    timer = null
  }
})
</script>

<style scoped>
/* 覆盖 Element Plus 的一些默认间距 */
/* .el-row {
  margin-bottom: 0;
} */
</style>