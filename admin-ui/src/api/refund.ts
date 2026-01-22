import request from '@/utils/http'

export interface RefundRequest {
  id: number
  request_no: string
  user_id: number
  order_id: number
  requested_amount: number
  approved_amount: number
  reason: string
  admin_note: string
  status: string
  created_at: string
  updated_at: string
  user?: { username: string }
  order?: { order_no: string; amount: number; membership_start_at?: string; membership_end_at?: string }
}

export interface RefundListResult {
  records: RefundRequest[]
  total: number
  current: number
  size: number
}

export function fetchRefundList(params?: any) {
  return request.get<RefundListResult>({
    url: '/api/v1/admin/refunds',
    params
  })
}

export function approveRefund(id: number, data?: { amount?: number; note?: string }) {
  return request.post({
    url: `/api/v1/admin/refunds/${id}/approve`,
    data
  })
}

export function rejectRefund(id: number, data: { note: string }) {
  return request.post({
    url: `/api/v1/admin/refunds/${id}/reject`,
    data
  })
}

