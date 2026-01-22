import request from '@/utils/http'

export interface AccountDeletionRequest {
  id: number
  user_id: number
  username: string
  status: 'pending' | 'approved' | 'rejected' | 'revoked' | 'completed'
  reason: string
  admin_note?: string
  purge_at?: string
  created_at: string
  updated_at: string
}

export interface AccountDeletionListResponse {
  records: AccountDeletionRequest[]
  total: number
  current: number
  size: number
}

// 管理员获取列表
export function fetchAdminDeletionList(params: {
  page?: number
  size?: number
  status?: string
  username?: string
}) {
  return request.get<AccountDeletionListResponse>({
    url: '/api/v1/admin/account-deletions',
    params
  })
}

// 管理员通过
export function approveDeletion(id: number, note?: string) {
  return request.post({
    url: `/api/v1/admin/account-deletions/${id}/approve`,
    data: { note }
  })
}

// 管理员驳回
export function rejectDeletion(id: number, reason: string) {
  return request.post({
    url: `/api/v1/admin/account-deletions/${id}/reject`,
    data: { reason }
  })
}
