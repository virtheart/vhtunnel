import request from '@/utils/http'

export interface ServerNode {
  id: number
  name: string
  ip: string
  bind_port: number
  region: string
  provider: string
  description: string
  status: 'online' | 'offline' | 'maintenance'
  created_at: string
  cpu_limit: number
  memory_limit: number
  bandwidth_limit: number
  max_tunnels: number
  is_free_node: boolean
}

export const fetchNodeList = (params?: any) => {
  return request.get({
    url: '/api/v1/nodes',
    params
  })
}

export const getAvailableNodes = () => {
  return request.get({
    url: '/api/v1/nodes/available'
  })
}

export const createNode = (data: any) => {
  // 使用新的添加节点接口
  return request.post<any>({
    url: '/api/v1/nodes/add',
    data
  })
}

export const getSecret = (id: number) => {
  return request.get<any>({
    url: `/api/v1/nodes/${id}/secret`
  })
}

export const updateNode = (id: number, data: any) => {
  return request.put({
    url: `/api/v1/nodes/${id}`,
    data
  })
}

export const deleteNode = (id: number) => {
  return request.del({
    url: `/api/v1/nodes/${id}`
  })
}

export const getNodeHistoryTraffic = (id: number) => {
  return request.get({
    url: `/api/v1/nodes/${id}/traffic/history`
  })
}

export const getNodeMetricsHistory = (id: number) => {
  return request.get({
    url: `/api/v1/nodes/${id}/metrics/history`
  })
}
