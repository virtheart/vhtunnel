<!-- 工作台页面 -->
<template>
  <div class="console-dashboard">
    <!-- Row 1: Key Metrics Cards (Business & Ops) -->
    <CardList :stats="stats"></CardList>

    <!-- Row 2: Main Trends (Financial & Growth) -->
    <ElRow :gutter="20">
      <ElCol :sm="24" :md="12" :lg="12">
        <RevenueChart :stats="stats" />
      </ElCol>
      <ElCol :sm="24" :md="12" :lg="12">
        <UserGrowthChart :stats="stats" />
      </ElCol>
    </ElRow>

    <!-- Row 3: Technical Deep Dive -->
    <ElRow :gutter="20">
      <ElCol :sm="24" :md="12" :lg="12">
        <TrafficTrend :stats="stats" />
      </ElCol>
      <ElCol :sm="24" :md="12" :lg="12">
        <ConcurrencyTrend :stats="stats" />
      </ElCol>
    </ElRow>

    <!-- Row 4: Distribution -->
    <ElRow :gutter="20">
      <ElCol :sm="24" :md="12" :lg="12">
        <PlanPie :stats="stats" />
      </ElCol>
      <ElCol :sm="24" :md="12" :lg="12">
        <ProtocolPie :stats="stats" />
      </ElCol>
    </ElRow>

    <!-- Row 5: Rankings & Lists -->
    <ElRow :gutter="20">
      <ElCol :sm="24" :md="12" :lg="12">
        <TopRanking title="流量消耗 Top 5 隧道" :data="stats?.traffic.top_tunnels || []" type="tunnel" />
      </ElCol>
      <ElCol :sm="24" :md="12" :lg="12">
        <TopRanking title="流量消耗 Top 5 用户" :data="stats?.traffic.top_users || []" type="user" />
      </ElCol>
    </ElRow>

    <!-- Row 6: Infrastructure Status -->
    <ElRow :gutter="20">
      <ElCol :span="24">
        <NodeRank :stats="stats" />
      </ElCol>
    </ElRow>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { getDashboardStats, DashboardStats } from '@/api/dashboard'
import CardList from './modules/card-list.vue'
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
// ... rest remains same

const fetchData = async () => {
  try {
    const res = await getDashboardStats()
    stats.value = res as any // Type assertion if response wrapper differs
  } catch (e) {
    console.error(e)
  }
}

onMounted(() => {
  fetchData()
})
</script>

<style scoped>
.console-dashboard {
  padding: 10px;
}
</style>