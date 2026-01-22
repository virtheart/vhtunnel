import { AppRouteRecord } from '@/types/router'

export const systemRoutes: AppRouteRecord[] = [
  // 系统管理: 用户管理, 个人中心(隐藏)
  {
    path: '/system',
    name: 'SystemRoot',
    component: '/index/index',
    meta: {
      title: '系统管理',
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
          icon: 'ri:user-line',
          keepAlive: true,
          roles: ['admin']
        }
      },
      {
        path: 'realname',
        name: 'Realname',
        component: '/system/realname',
        meta: {
          title: '实名认证',
          icon: 'ri:id-card-line',
          keepAlive: true,
          roles: ['admin']
        }
      },
      {
        path: 'account-deletions',
        name: 'AccountDeletionAdmin',
        component: '/system/account-deletion-admin',
        meta: {
          title: '注销审核',
          icon: 'ri:user-unfollow-line',
          keepAlive: true,
          roles: ['admin']
        }
      },
      {
        path: 'log',
        name: 'SystemLog',
        component: '/system/log',
        meta: {
          title: '操作日志',
          icon: 'ri:file-list-line',
          keepAlive: true,
          roles: ['admin']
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
          isHideTab: true,
          roles: ['admin', 'user']
        }
      },
      {
        path: 'account-deletion',
        name: 'AccountDeletion',
        component: '/system/account-deletion',
        meta: {
          title: '注销账号',
          isHide: true,
          keepAlive: true,
          isHideTab: true,
          roles: ['admin', 'user']
        }
      }
    ]
  },
  
  // 业务管理: 节点管理, 隧道管理
  {
    path: '/business',
    name: 'BusinessRoot',
    component: '/index/index',
    meta: {
      title: '业务管理',
      icon: 'ri:apps-line',
      roles: ['admin', 'user']
    },
    children: [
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
        path: 'tunnel',
        name: 'Tunnel',
        component: '/system/tunnel',
        meta: {
          title: '隧道管理',
          icon: 'ri:links-line',
          keepAlive: true,
          roles: ['admin', 'user']
        }
      }
    ]
  },

  // 财务管理: 套餐管理, 支付配置, 订单管理
  {
    path: '/finance',
    name: 'FinanceRoot',
    component: '/index/index',
    meta: {
      title: '财务管理',
      icon: 'ri:money-cny-circle-line',
      roles: ['admin']
    },
    children: [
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
      }
    ]
  }
]
