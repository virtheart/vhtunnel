<template>
  <div class="order-page art-full-height">
    <ElCard class="art-table-card" shadow="never">
      <ArtTableHeader v-model:columns="columnChecks" :loading="loading" @refresh="refreshData" />

      <ArtTable
        :loading="loading"
        :data="data"
        :columns="columns"
        :pagination="pagination"
        @pagination:size-change="handleSizeChange"
        @pagination:current-change="handleCurrentChange"
      >
      </ArtTable>
    </ElCard>
  </div>
</template>

<script setup lang="ts">
  import { h } from 'vue'
  import { useTable } from '@/hooks/core/useTable'
  import { fetchOrderList, Order } from '@/api/order'
  import { ElTag } from 'element-plus'
  import ArtTableHeader from '@/components/core/tables/art-table-header/index.vue'
  import ArtTable from '@/components/core/tables/art-table/index.vue'

  defineOptions({ name: 'OrderList' })

  const formatAmount = (amount: number) => `¥${(amount / 100).toFixed(2)}`

  const getStatusTag = (status: string) => {
    switch(status) {
      case 'paid': return 'success'
      case 'pending': return 'warning'
      case 'cancelled': return 'info'
      default: return ''
    }
  }

  const getStatusText = (status: string) => {
    switch(status) {
      case 'paid': return '已支付'
      case 'pending': return '待支付'
      case 'cancelled': return '已取消'
      case 'closed': return '已关闭'
      case 'failed': return '支付失败'
      default: return status
    }
  }

  const getPaymentMethodText = (method: string) => {
    switch(method) {
      case 'alipay': return '支付宝'
      case 'wechat': return '微信支付'
      default: return method
    }
  }

  const {
    columns,
    columnChecks,
    data,
    loading,
    pagination,
    handleSizeChange,
    handleCurrentChange,
    refreshData
  } = useTable({
    core: {
      apiFn: fetchOrderList,
      columnsFactory: () => [
        { prop: 'order_no', label: '订单号', minWidth: 180 },
        { 
          prop: 'user.username', 
          label: '用户名', 
          width: 120,
          formatter: (row: Order) => row.user?.username || row.user_id 
        },
        { 
          prop: 'plan.name', 
          label: '套餐名称', 
          width: 120,
          formatter: (row: Order) => row.plan?.name || row.plan_id 
        },
        { 
          prop: 'amount', 
          label: '金额', 
          width: 100,
          formatter: (row: Order) => formatAmount(row.amount)
        },
        { 
          prop: 'payment_method', 
          label: '支付方式', 
          width: 100,
          formatter: (row: Order) => getPaymentMethodText(row.payment_method)
        },
        { 
          prop: 'status', 
          label: '状态', 
          width: 100, 
          formatter: (row: Order) => h(ElTag, { type: getStatusTag(row.status) as any }, () => getStatusText(row.status))
        },
        { prop: 'transaction_id', label: '交易流水号', minWidth: 180 },
        { prop: 'created_at', label: '创建时间', width: 180, formatter: (row: Order) => new Date(row.created_at).toLocaleString() }
      ]
    }
  })
</script>
