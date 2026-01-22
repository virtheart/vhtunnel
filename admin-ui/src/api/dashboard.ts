import request from '@/utils/http'

export interface DashboardStats {
  traffic: {
    total_in: number
    total_out: number
    trend: Array<{
      time: string
      in: number
      out: number
    }>
    comparison: {
      today: number
      yesterday: number
      growth: number
    }
    top_tunnels: Array<{
      tunnel_id: number
      name: string
      total: number
      user: string
    }>
    top_users: Array<{
      user_id: number
      username: string
      total: number
    }>
    protocol: {
      tcp: number
      udp: number
      http: number
    }
  }
  tunnels: {
    total: number
    active: number
    online: number
    offline: number
    type_tcp: number
    type_udp: number
    type_http: number
  }
  nodes: {
    stats: {
      total: number
      online: number
      offline: number
    }
    ranking: Array<{
      id: number
      name: string
      status: string
      load: number
    }>
    concurrency_trend: Array<{
      time: string
      value: number
    }>
  }
  users: {
    total: number
    new_today: number
    trend: Array<{
      date: string
      count: number
    }>
  }
  finance: {
    order_stats: {
      total: number
      paid: number
      pending: number
      conversion_rate: number
      revenue_today: number
      revenue_growth: number
    }
    revenue_trend: Array<{
      date: string
      amount: number
    }>
    plan_distribution: Array<{
      name: string
      count: number
    }>
  }
}

export const getDashboardStats = () => {
  return request.get<DashboardStats>({
    url: '/api/v1/dashboard/stats'
  })
}
