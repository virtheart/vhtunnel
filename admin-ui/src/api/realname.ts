import request from '@/utils/http'

export interface RealnameSearchParams {
  page?: number
  pageSize?: number
  status?: string
  type?: string
  name?: string
}

export interface Realname {
  id: number
  user_id: number
  type: 'personal' | 'company'
  status: 'pending' | 'verified' | 'rejected'
  personal_name?: string
  personal_id_card_no?: string
  personal_id_card_front_url?: string
  personal_id_card_back_url?: string
  company_name?: string
  credit_code?: string
  business_license_url?: string
  principal_name?: string
  principal_mobile?: string
  principal_id_card_no?: string
  principal_id_card_front_url?: string
  principal_id_card_back_url?: string
  reject_reason?: string
  verified_at?: string
  submitted_at: string
  created_at: string
  updated_at: string
  user?: {
    username: string
    email: string
  }
}

export interface RealnameList {
  records: Realname[]
  total: number
  current: number
  size: number
}

// 获取实名认证列表
export function fetchRealnameList(params: RealnameSearchParams) {
  return request.get<RealnameList>({
    url: '/api/v1/admin/realnames',
    params
  })
}

// 获取实名认证详情
export function fetchRealnameDetail(id: number) {
  // 后端未提供单独的详情接口，列表接口通常已包含足够信息
  // 如果需要，可以复用列表接口并带上 ID 过滤，或者前端从列表中查找
  return Promise.reject(new Error('API not implemented'))
}

// 审核通过
export function verifyRealname(id: number) {
  return request.post({
    url: `/api/v1/admin/realnames/${id}/approve`
  })
}

// 驳回
export function rejectRealname(id: number, reason: string) {
  return request.post({
    url: `/api/v1/admin/realnames/${id}/reject`,
    data: { reason }
  })
}

// 获取操作历史
export function fetchRealnameOps(id: number, params?: { current?: number, size?: number }) {
  return request.get({
    url: `/api/v1/admin/realnames/${id}/ops`,
    params
  })
}
