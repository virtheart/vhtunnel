import request from '@/utils/http'

export interface Order {
  id: number
  order_no: string
  user_id: number
  user?: { username: string }
  amount: number
  status: string
  payment_method: string
  transaction_id: string
  plan_id: number
  plan?: { name: string }
  created_at: string
  updated_at: string
}

export function fetchOrderList(params?: any) {
  return request.get<Order[]>({
    url: '/api/v1/admin/orders',
    params
  })
}
