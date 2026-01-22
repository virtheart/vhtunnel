import request from '@/utils/http'

export interface AccountDeletionRequest {
  id: number
  user_id: number
  status: 'pending' | 'approved' | 'rejected' | 'revoked'
  agree_delete_tunnels: boolean
  agree_delete_traffic: boolean
  agree_delete_other: boolean
  confirm_text: string
  admin_id?: number
  admin_name?: string
  admin_note?: string
  reviewed_at?: string
  approved_at?: string
  rejected_at?: string
  revoked_at?: string
  purge_at?: string
  created_at: string
  updated_at: string
}

export interface SubmitAccountDeletionPayload {
  agree_delete_tunnels: boolean
  agree_delete_traffic: boolean
  agree_delete_other: boolean
  confirm_text: string
}

export function getMyAccountDeletion() {
  return request.get<AccountDeletionRequest | null>({
    url: '/api/v1/user/account-deletion'
  })
}

export function submitAccountDeletion(data: SubmitAccountDeletionPayload) {
  return request.post<AccountDeletionRequest>({
    url: '/api/v1/user/account-deletion',
    data
  })
}

export function revokeAccountDeletion() {
  return request.post<AccountDeletionRequest>({
    url: '/api/v1/user/account-deletion/revoke'
  })
}

export function adminListAccountDeletions(params: { current?: number; size?: number; status?: string }) {
  return request.get<{ records: AccountDeletionRequest[]; total: number; current: number; size: number }>({
    url: '/api/v1/admin/account-deletions',
    params
  })
}

export function adminApproveAccountDeletion(id: number, note?: string) {
  return request.post<AccountDeletionRequest>({
    url: `/api/v1/admin/account-deletions/${id}/approve`,
    data: { note }
  })
}

export function adminRejectAccountDeletion(id: number, reason: string) {
  return request.post<AccountDeletionRequest>({
    url: `/api/v1/admin/account-deletions/${id}/reject`,
    data: { reason }
  })
}
