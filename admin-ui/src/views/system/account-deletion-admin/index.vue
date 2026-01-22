<template>
  <div class="account-deletion-admin-page art-full-height">
    <div class="mb-4 bg-white p-4 rounded-lg">
      <el-form :inline="true" :model="searchForm">
        <el-form-item label="状态">
          <el-select v-model="searchForm.status" placeholder="全部状态" clearable style="width: 160px">
            <el-option label="待审核" value="pending" />
            <el-option label="已通过" value="approved" />
            <el-option label="已驳回" value="rejected" />
            <el-option label="已撤回" value="revoked" />
          </el-select>
        </el-form-item>
        <el-form-item>
          <el-button type="primary" @click="handleSearch">查询</el-button>
          <el-button @click="resetSearch">重置</el-button>
        </el-form-item>
      </el-form>
    </div>

    <ElCard class="art-table-card" shadow="never">
      <div class="mb-4 flex justify-between items-center">
        <h3 class="font-bold text-gray-700">注销申请列表</h3>
        <el-button @click="refreshData">刷新</el-button>
      </div>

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
  import { useTable } from '@/hooks/core/useTable'
  import {
    adminApproveAccountDeletion,
    adminListAccountDeletions,
    adminRejectAccountDeletion,
    AccountDeletionRequest
  } from '@/api/accountDeletion'
  import { ElButton, ElMessage, ElMessageBox, ElTag } from 'element-plus'
  import { h, reactive } from 'vue'

  defineOptions({ name: 'AccountDeletionAdmin' })

  const searchForm = reactive({
    status: undefined as string | undefined
  })

  const STATUS_CONFIG: Record<string, { type: any; text: string }> = {
    pending: { type: 'warning', text: '待审核' },
    approved: { type: 'danger', text: '已通过' },
    rejected: { type: 'info', text: '已驳回' },
    revoked: { type: 'info', text: '已撤回' }
  }

  const {
    columns,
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
      apiFn: adminListAccountDeletions as any,
      apiParams: searchForm,
      columnsFactory: () => [
        { type: 'index', width: 60, label: '序号' },
        { prop: 'id', label: '申请ID', width: 90 },
        { prop: 'user_id', label: '用户ID', width: 90 },
        {
          prop: 'status',
          label: '状态',
          width: 120,
          formatter: (row: AccountDeletionRequest) => {
            const cfg = STATUS_CONFIG[row.status] || { type: 'info', text: row.status }
            return h(ElTag, { type: cfg.type }, () => cfg.text)
          }
        },
        { prop: 'created_at', label: '提交时间', minWidth: 180 },
        { prop: 'purge_at', label: '预计清理时间', minWidth: 180 },
        { prop: 'admin_note', label: '备注/原因', minWidth: 220 },
        {
          label: '操作',
          width: 220,
          fixed: 'right',
          formatter: (row: AccountDeletionRequest) => {
            const disabled = row.status !== 'pending'
            return h('div', { class: 'flex gap-2' }, [
              h(
                ElButton,
                {
                  type: 'success',
                  size: 'small',
                  disabled,
                  onClick: () => handleApprove(row)
                },
                () => '通过'
              ),
              h(
                ElButton,
                {
                  type: 'danger',
                  size: 'small',
                  disabled,
                  onClick: () => handleReject(row)
                },
                () => '驳回'
              )
            ])
          }
        }
      ]
    }
  })

  const handleSearch = () => {
    searchParams.value.page = 1
    getData()
  }

  const resetSearch = () => {
    resetSearchParams()
    searchForm.status = undefined
    getData()
  }

  const handleApprove = async (row: AccountDeletionRequest) => {
    try {
      const res = await ElMessageBox.prompt('可选：填写审核备注', '通过注销申请', {
        confirmButtonText: '通过',
        cancelButtonText: '取消',
        inputPlaceholder: '备注（可不填）'
      })
      await adminApproveAccountDeletion(row.id, res?.value || '')
      ElMessage.success('已通过')
      refreshData()
    } catch (e) {
    }
  }

  const handleReject = async (row: AccountDeletionRequest) => {
    try {
      const res = await ElMessageBox.prompt('请填写驳回原因', '驳回注销申请', {
        confirmButtonText: '驳回',
        cancelButtonText: '取消',
        inputPlaceholder: '原因（必填）',
        inputValidator: (val) => !!val || '请输入驳回原因'
      })
      await adminRejectAccountDeletion(row.id, res.value)
      ElMessage.success('已驳回')
      refreshData()
    } catch (e) {
    }
  }
</script>

