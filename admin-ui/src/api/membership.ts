import request from '@/utils/http'

export interface MembershipPlan {
  id?: number
  name: string
  price: number
  max_tunnels: number
  max_total_concurrency: number
  max_tunnel_concurrency: number
  is_default: boolean
  created_at?: string
  updated_at?: string
}

export function fetchPlanList() {
  return request.get<MembershipPlan[]>({
    url: '/api/v1/membership/plans'
  })
}

export function createPlan(data: MembershipPlan) {
  return request.post({
    url: '/api/v1/admin/membership/plans',
    data
  })
}

export function updatePlan(id: number, data: MembershipPlan) {
  return request.put({
    url: `/api/v1/admin/membership/plans/${id}`,
    data
  })
}

export function deletePlan(id: number) {
  return request.del({
    url: `/api/v1/admin/membership/plans/${id}`
  })
}
