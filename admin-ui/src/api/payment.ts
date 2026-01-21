import request from '@/utils/http'

export interface PaymentConfig {
  id?: number
  provider: string
  config_json: string
  is_enabled: boolean
  created_at?: string
  updated_at?: string
}

export function fetchPaymentConfigs() {
  return request.get<PaymentConfig[]>({
    url: '/api/v1/admin/payment/configs'
  })
}

export function upsertPaymentConfig(data: { provider: string; config_json: string; is_enabled: boolean }) {
  return request.post({
    url: '/api/v1/admin/payment/configs',
    data
  })
}
