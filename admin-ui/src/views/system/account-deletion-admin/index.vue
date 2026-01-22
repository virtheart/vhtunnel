<!-- 注销申请审核页面 -->
<template>
  <div class="account-deletion-admin-page art-full-height">
    <!-- 搜索栏 -->
    <div class="mb-4 bg-white p-4 rounded-lg">
      <el-form :inline="true" :model="searchForm" class="demo-form-inline">
        <el-form-item label="状态">
          <el-select v-model="searchForm.status" placeholder="全部状态" clearable style="width: 150px">
            <el-option label="待审核" value="pending" />
            <el-option label="已通过" value="approved" />
            <el-option label="已驳回" value="rejected" />
            <el-option label="已撤回" value="revoked" />
            <el-option label="已完成" value="completed" />
          </el-select>
        </el-form-item>
        <el-form-item label="用户名">
          <el-input v-model="searchForm.username" placeholder="请输入用户名" clearable />
        </el-form-item>
        <el-form-item>
          <el-button type="primary" @click="handleSearch">查询</el-button>
          <el-button @click="resetSearch">重置</el-button>
        </el-form-item>
      </el-form>
    </div>

    <ElCard class="art-table-card" shadow="never">
      <!-- 表格头部 -->
      <div class="mb-4 flex justify-between items-center">
        <h3 class="font-bold text-gray-700">注销申请列表</h3>
        <el-button @click="refreshData">刷新</el-button>
      </div>

      <!-- 表格 -->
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

    <!-- 审核弹窗 -->
    <el-dialog v-model="auditDialogVisible" :title="auditType === 'approve' ? '通过申请' : '驳回申请'" width="500px">
      <el-form :model="auditForm" label-width="80px">
        <el-form-item v-if="auditType === 'approve'" label="备注">
          <el-input v-model="auditForm.note" type="textarea" placeholder="可选备注" />
        </el-form-item>
        <el-form-item v-else label="驳回原因" required>
          <el-input v-model="auditForm.reason" type="textarea" placeholder="请输入驳回原因" />
        </el-form-item>
      </el-form>
      <template #footer>
        <span class="dialog-footer">
          <el-button @click="auditDialogVisible = false">取消</el-button>
          <el-button type="primary" @click="submitAudit">确定</el-button>
        </span>
      </template>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
  import { useTable } from '@/hooks/core/useTable'
  import { fetchAdminDeletionList, approveDeletion, rejectDeletion, AccountDeletionRequest } from '@/api/accountDeletion'
  import { ElMessage, ElTag, ElButton } from 'element-plus'
  import { ref, reactive, h } from 'vue'

  defineOptions({ name: 'AccountDeletionAdmin' })

  // 弹窗相关
  const auditDialogVisible = ref(false)
  const auditType = ref<'approve' | 'reject'>('approve')
  const currentId = ref(0)
  const auditForm = reactive({
    note: '',
    reason: ''
  })

  // 搜索表单
  const searchForm = reactive({
    status: undefined,
    username: undefined
  })

  const STATUS_MAP: Record<string, { type: string; text: string }> = {
    pending: { type: 'warning', text: '待审核' },
    approved: { type: 'success', text: '已通过' },
    rejected: { type: 'danger', text: '已驳回' },
    revoked: { type: 'info', text: '已撤回' },
    completed: { type: 'info', text: '已完成' }
  }

  const {
    columns,
    data,
    loading,
    pagination,
    getData,
    handleSizeChange,
    handleCurrentChange,
    refreshData
  } = useTable({
    core: {
      apiFn: fetchAdminDeletionList,
      apiParams: searchForm,
      columnsFactory: () => [
        { prop: 'id', label: 'ID', width: 80 },
        { prop: 'username', label: '用户名', width: 150 },
        {
          prop: 'status',
          label: '状态',
          width: 100,
          formatter: (row: AccountDeletionRequest) => {
            const config = STATUS_MAP[row.status] || { type: 'info', text: row.status }
            return h(ElTag, { type: config.type as any }, () => config.text)
          }
        },
        { prop: 'reason', label: '申请原因', minWidth: 200 },
        { prop: 'created_at', label: '申请时间', width: 180 },
        { prop: 'purge_at', label: '预计清理时间', width: 180 },
        {
          label: '操作',
          width: 200,
          fixed: 'right',
          formatter: (row: AccountDeletionRequest) => {
            if (row.status !== 'pending') return null
            return h('div', [
              h(
                ElButton,
                {
                  type: 'primary',
                  link: true,
                  onClick: () => openAudit(row, 'approve')
                },
                () => '通过'
              ),
              h(
                ElButton,
                {
                  type: 'danger',
                  link: true,
                  onClick: () => openAudit(row, 'reject')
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
    getData()
  }

  const resetSearch = () => {
    searchForm.status = undefined
    searchForm.username = undefined
    getData()
  }

  const openAudit = (row: AccountDeletionRequest, type: 'approve' | 'reject') => {
    currentId.value = row.id
    auditType.value = type
    auditForm.note = ''
    auditForm.reason = ''
    auditDialogVisible.value = true
  }

  const submitAudit = async () => {
    if (auditType.value === 'reject' && !auditForm.reason) {
      ElMessage.warning('请输入驳回原因')
      return
    }

    try {
      if (auditType.value === 'approve') {
        await approveDeletion(currentId.value, auditForm.note)
        ElMessage.success('已通过申请')
      } else {
        await rejectDeletion(currentId.value, auditForm.reason)
        ElMessage.success('已驳回申请')
      }
      auditDialogVisible.value = false
      refreshData()
    } catch (error) {
      console.error(error)
    }
  }
</script>
