import request from '@/utils/http'

export interface Tunnel {
  id: number
  user_id: number
  node_id: number
  name: string
  type: 'tcp' | 'udp' | 'http'
  local_ip: string
  local_port: number
  remote_port: number
  domain: string
  status: 'active' | 'disabled'
  created_at: string
  server_node?: {
    name: string
    address: string
  }
}

export const fetchTunnelList = (params?: any) => {
  return request.get({
    url: '/api/v1/tunnels',
    params
  })
}

export const createTunnel = (data: any) => {
  return request.post({
    url: '/api/v1/tunnels',
    data
  })
}

export const updateTunnel = (id: number, data: any) => {
  return request.put({
    url: `/api/v1/tunnels/${id}`,
    data
  })
}

export const deleteTunnel = (id: number) => {
  return request.del({
    url: `/api/v1/tunnels/${id}`
  })
}

export const getTunnelLiveTraffic = (id: number) => {
  return request.get({
    url: `/api/v1/tunnels/${id}/traffic/live`
  })
}

export const getTunnelHistoryTraffic = (id: number) => {
  return request.get({
    url: `/api/v1/tunnels/${id}/traffic/history`
  })
}
