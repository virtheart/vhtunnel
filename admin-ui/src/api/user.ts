import request from '@/utils/http'
import { AppRouteRecord } from '@/types/router'

// 获取用户列表
export function fetchGetUserList(params: Api.SystemManage.UserSearchParams) {
  return request.get<Api.SystemManage.UserList>({
    url: '/api/v1/users',
    params
  })
}

// 更新用户
export function updateUser(id: number, data: any) {
  return request.put({
    url: `/api/v1/users/${id}`,
    data
  })
}

// 删除用户
export function deleteUser(id: number) {
  return request.delete({
    url: `/api/v1/users/${id}`
  })
}

// 获取角色列表
export function fetchGetRoleList(params: Api.SystemManage.RoleSearchParams) {
  return request.get<Api.SystemManage.RoleList>({
    url: '/api/role/list', // 暂时保留，后端未实现
    params
  })
}

// 获取菜单列表
export function fetchGetMenuList() {
  return request.get<AppRouteRecord[]>({
    url: '/api/v3/system/menus/simple' // 暂时保留，Mock
  })
}
