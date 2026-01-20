import request from '@/utils/http'

/**
 * 登录
 * @param params 登录参数
 * @returns 登录响应
 */
export function fetchLogin(params: Api.Auth.LoginParams) {
  return request.post<Api.Auth.LoginResponse>({
    url: '/api/v1/auth/login',
    params
    // showSuccessMessage: true // 显示成功消息
    // showErrorMessage: false // 不显示错误消息
  })
}

/**
 * 刷新 Token
 * @param params 刷新参数
 * @returns 新的 Token
 */
export function fetchRefreshToken(params: { refreshToken: string }) {
  // 注意：这里需要跳过 request 拦截器中的 Authorization header 覆盖逻辑（如果是用 axiosInstance 可能需要特殊处理）
  // 但我们目前的 http 封装自动带的是 accessToken，而刷新接口是在 accessToken 过期时调用的
  // 后端刷新接口不需要 accessToken，只需要 refreshToken
  // 在 http/index.ts 的 request 拦截器中，我们附加的是 store 中的 accessToken
  // 刷新时 store 中的 accessToken 可能已过期，但没关系，后端刷新接口应该只校验 body 中的 refreshToken，或者忽略 Authorization header
  return request.post<Api.Auth.LoginResponse>({
    url: '/api/v1/auth/refresh-token',
    params
  })
}

/**
 * 获取用户信息
 * @returns 用户信息
 */
export function fetchGetUserInfo() {
  return request.get<Api.Auth.UserInfo>({
    url: '/api/v1/user/info'
    // 自定义请求头
    // headers: {
    //   'X-Custom-Header': 'your-custom-value'
    // }
  })
}
