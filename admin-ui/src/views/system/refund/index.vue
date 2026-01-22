<template>
  <div class="refund-page art-full-height">
    <ElCard class="art-table-card" shadow="never">
      <ArtTableHeader v-model:columns="columnChecks" :loading="loading" @refresh="refreshData">
        <template #left>
          <ElSpace wrap>
            <ElInput v-model="searchForm.order_no" placeholder="订单号" clearable style="width: 200px" />
            <ElInput v-model="searchForm.username" placeholder="用户名" clearable style="width: 160px" />
            <ElSelect v-model="searchForm.status" placeholder="状态" clearable style="width: 160px">
              <ElOption label="待审核" value="pending_review" />
              <ElOption label="处理中" value="processing" />
              <ElOption label="成功" value="succeeded" />
              <ElOption label="失败" value="failed" />
              <ElOption label="拒绝" value="rejected" />
            </ElSelect>
            <ElButton type="primary" @click="handleSearch">查询</ElButton>
            <ElButton @click="handleReset">重置</ElButton>
          </ElSpace>
        </template>
      </ArtTableHeader>

      <ArtTable
        :loading="loading"
        :data="data"
        :columns="columns"
        :pagination="pagination"
        @pagination:size-change="handleSizeChange"
        @pagination:current-change="handleCurrentChange"
      />
    </ElCard>
  </div>
</template>

<script setup lang="ts">
  import { h, ref } from 'vue'
  import { ElMessage, ElMessageBox, ElTag } from 'element-plus'
  import ArtTableHeader from '@/components/core/tables/art-table-header/index.vue'
  import ArtTable from '@/components/core/tables/art-table/index.vue'
  import { useTable } from '@/hooks/core/useTable'
  import { approveRefund, fetchRefundList, rejectRefund, RefundRequest } from '@/api/refund'

  defineOptions({ name: 'RefundList' })

  const searchForm = ref({
    order_no: undefined as string | undefined,
    username: undefined as string | undefined,
    status: undefined as string | undefined
  })

  const formatPrice = (cents: number) => `¥${((cents || 0) / 100).toFixed(2)}`

  const statusTag = (status: string) => {
    const map: Record<string, { type: any; text: string }> = {
      pending_review: { type: 'warning', text: '待审核' },
      processing: { type: 'info', text: '处理中' },
      succeeded: { type: 'success', text: '成功' },
      failed: { type: 'danger', text: '失败' },
      rejected: { type: 'danger', text: '拒绝' },
      approved: { type: 'info', text: '已同意' }
    }
    const cfg = map[status] || { type: 'info', text: status || '-' }
    return h(ElTag, { type: cfg.type }, () => cfg.text)
  }

  const {
    columns,
    columnChecks,
    data,
    loading,
    pagination,
    getData,
    searchParams,
    resetSearchParams,
    handleSizeChange,
    handleCurrentChange,
    refreshData
  } = useTable({
    core: {
      apiFn: fetchRefundList,
      apiParams: {
        ...searchForm.value
      },
      columnsFactory: () => [
        { type: 'index', width: 60, label: '序号' },
        { prop: 'request_no', label: '退款单号', minWidth: 220 },
        {
          prop: 'order',
          label: '订单号',
          minWidth: 220,
          formatter: (row: RefundRequest) => row.order?.order_no || '-'
        },
        {
          prop: 'user',
          label: '用户名',
          width: 140,
          formatter: (row: RefundRequest) => row.user?.username || '-'
        },
        {
          prop: 'requested_amount',
          label: '申请金额',
          width: 120,
          formatter: (row: RefundRequest) => formatPrice(row.requested_amount)
        },
        {
          prop: 'approved_amount',
          label: '同意金额',
          width: 120,
          formatter: (row: RefundRequest) => formatPrice(row.approved_amount)
        },
        {
          prop: 'status',
          label: '状态',
          width: 120,
          formatter: (row: RefundRequest) => statusTag(row.status)
        },
        {
          prop: 'created_at',
          label: '申请时间',
          minWidth: 180,
          formatter: (row: RefundRequest) => (row.created_at ? new Date(row.created_at).toLocaleString() : '-')
        },
        {
          prop: 'operation',
          label: '操作',
          width: 180,
          fixed: 'right',
          formatter: (row: RefundRequest) => {
            const disabled = row.status !== 'pending_review'
            return h(
              'div',
              { class: 'flex gap-2' },
              [
                h(
                  'span',
                  {
                    class: disabled ? 'text-slate-400 cursor-not-allowed' : 'text-emerald-600 cursor-pointer',
                    onClick: () => !disabled && handleApprove(row)
                  },
                  '同意'
                ),
                h(
                  'span',
                  {
                    class: disabled ? 'text-slate-400 cursor-not-allowed' : 'text-red-600 cursor-pointer',
                    onClick: () => !disabled && handleReject(row)
                  },
                  '拒绝'
                )
              ]
            )
          }
        }
      ]
    }
  })

  const handleSearch = () => {
    Object.assign(searchParams, searchForm.value)
    getData()
  }

  const handleReset = () => {
    searchForm.value = { order_no: undefined, username: undefined, status: undefined }
    resetSearchParams()
    refreshData()
  }

  const handleApprove = async (row: RefundRequest) => {
    const { value } = await ElMessageBox.prompt('管理员备注（可选）', '同意退款', {
      confirmButtonText: '确定',
      cancelButtonText: '取消',
      inputValue: ''
    })
    await approveRefund(row.id, { note: value || '' })
    ElMessage.success('已同意并执行退款')
    refreshData()
  }

  const handleReject = async (row: RefundRequest) => {
    const { value } = await ElMessageBox.prompt('请输入拒绝原因', '拒绝退款', {
      confirmButtonText: '确定',
      cancelButtonText: '取消',
      inputPattern: /.+/,
      inputErrorMessage: '拒绝原因不能为空'
    })
    await rejectRefund(row.id, { note: value })
    ElMessage.success('已拒绝')
    refreshData()
  }
</script>

