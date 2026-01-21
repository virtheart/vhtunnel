import { AppRouteRecord } from '@/types/router'

export const systemRoutes: AppRouteRecord = {
  path: '/system',
  name: 'System',
  component: '/index/index',
  meta: {
    title: 'menus.system.title',
    icon: 'ri:settings-3-line',
    roles: ['admin', 'user']
  },
  children: [
    {
      path: 'user',
      name: 'User',
      component: '/system/user',
      meta: {
        title: 'menus.system.user',
        icon: 'ri:user-line', // 添加图标
        keepAlive: true,
        roles: ['admin']
      }
    },
    {
      path: 'node',
      name: 'Node',
      component: '/system/node',
      meta: {
        title: '节点管理',
        icon: 'ri:server-line',
        keepAlive: true,
        roles: ['admin']
      }
    },
    {
      path: 'membership',
      name: 'MembershipPlan',
      component: '/system/membership',
      meta: {
        title: '套餐管理',
        icon: 'ri:vip-crown-line',
        keepAlive: true,
        roles: ['admin']
      }
    },
    {
      path: 'payment',
      name: 'PaymentConfig',
      component: '/system/payment',
      meta: {
        title: '支付配置',
        icon: 'ri:bank-card-line',
        keepAlive: true,
        roles: ['admin']
      }
    },
    {
      path: 'order',
      name: 'OrderList',
      component: '/system/order',
      meta: {
        title: '订单管理',
        icon: 'ri:file-list-3-line',
        keepAlive: true,
        roles: ['admin']
      }
    },
    {
      path: 'tunnel',
      name: 'Tunnel',
      component: '/system/tunnel',
      meta: {
        title: '隧道管理',
        icon: 'ri:links-line',
        keepAlive: true,
        roles: ['admin', 'user']
      }
    },
    {
      path: 'user-center',
      name: 'UserCenter',
      component: '/system/user-center',
      meta: {
        title: 'menus.system.userCenter',
        isHide: true,
        keepAlive: true,
        isHideTab: true
      }
    }
  ]
}
