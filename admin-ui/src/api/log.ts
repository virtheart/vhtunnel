import request from '@/utils/http'

export interface LogSearchParams {
  page?: number
  pageSize?: number
  user_id?: number
  admin_id?: number
  status_code?: number
  route?: string
  from?: string
  to?: string
}

export interface Log {
  id: number
  user_id?: number
  admin_id?: number
  method: string
  route: string
  ip: string
  user_agent: string
  status_code: number
  latency_ms: number
  params_json?: string
  error_message: string
  created_at: string
  user?: {
    username: string
  }
  admin?: {
    username: string
  }
}

export interface LogList {
  records: Log[]
  total: number
  current: number
  size: number
}

// 获取管理员操作日志
export function fetchAdminLogList(params: LogSearchParams) {
  return request.get<LogList>({
    url: '/api/v1/admin/logs/admin',
    params
  })
}

// 获取用户操作日志
export function fetchUserLogList(params: LogSearchParams) {
  return request.get<LogList>({
    url: '/api/v1/admin/logs/user',
    params
  })
}
