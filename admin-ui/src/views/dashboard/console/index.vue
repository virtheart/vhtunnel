<!-- 工作台页面 -->
<template>
  <div class="console-dashboard">
    <!-- Row 1: Key Metrics Cards -->
    <CardList :stats="stats"></CardList>

    <!-- Row 2: Traffic Intelligence -->
    <ElRow :gutter="20">
      <ElCol :sm="24" :md="16" :lg="16">
        <TrafficTrend :stats="stats" />
      </ElCol>
      <ElCol :sm="24" :md="8" :lg="8">
        <ProtocolPie :stats="stats" />
      </ElCol>
    </ElRow>

    <!-- Row 3: Top Consumers -->
    <ElRow :gutter="20">
      <ElCol :sm="24" :md="12" :lg="12">
        <TopRanking title="流量消耗 Top 5 隧道" :data="stats?.traffic.top_tunnels || []" type="tunnel" />
      </ElCol>
      <ElCol :sm="24" :md="12" :lg="12">
        <TopRanking title="流量消耗 Top 5 用户" :data="stats?.traffic.top_users || []" type="user" />
      </ElCol>
    </ElRow>

    <!-- Row 4: Infrastructure -->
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
import TrafficTrend from './modules/traffic-trend.vue'
import ProtocolPie from './modules/protocol-pie.vue'
import TopRanking from './modules/top-ranking.vue'
import NodeRank from './modules/node-rank.vue'

defineOptions({ name: 'Console' })
// ... rest of the script remains same
const stats = ref<DashboardStats | null>(null)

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