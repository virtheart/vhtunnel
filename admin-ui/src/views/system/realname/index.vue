<!-- 实名认证管理页面 -->
<template>
  <div class="realname-page art-full-height">
    <!-- 搜索栏 -->
    <div class="mb-4 bg-white p-4 rounded-lg">
      <el-form :inline="true" :model="searchForm" class="demo-form-inline">
        <el-form-item label="状态">
          <el-select v-model="searchForm.status" placeholder="全部状态" clearable style="width: 150px">
            <el-option label="待审核" value="pending" />
            <el-option label="已认证" value="verified" />
            <el-option label="已驳回" value="rejected" />
            <el-option label="未认证" value="unverified" />
          </el-select>
        </el-form-item>
        <el-form-item label="类型">
          <el-select v-model="searchForm.type" placeholder="全部类型" clearable style="width: 150px">
            <el-option label="个人" value="personal" />
            <el-option label="企业" value="company" />
          </el-select>
        </el-form-item>
        <el-form-item label="姓名/企业名">
          <el-input v-model="searchForm.name" placeholder="请输入姓名或企业名称" clearable />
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
        <h3 class="font-bold text-gray-700">认证列表</h3>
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

      <!-- 审核弹窗 -->
      <AuditDialog
        v-model:visible="auditDialogVisible"
        :data="currentAuditData"
        @submit="handleAuditSubmit"
      />
    </ElCard>
  </div>
</template>

<script setup lang="ts">
  import { useTable } from '@/hooks/core/useTable'
  import { fetchRealnameList, verifyRealname, rejectRealname, Realname } from '@/api/realname'
  import AuditDialog from './modules/audit-dialog.vue'
  import { ElTag, ElMessage, ElButton, ElImage } from 'element-plus'
  import { h, ref, reactive } from 'vue'

  defineOptions({ name: 'Realname' })

  // 弹窗相关
  const auditDialogVisible = ref(false)
  const currentAuditData = ref<Realname | null>(null)

  // 搜索表单
  const searchForm = reactive({
    status: undefined,
    type: undefined,
    name: undefined
  })

  // 状态配置
  const STATUS_CONFIG = {
    'pending': { type: 'warning', text: '待审核' },
    'verified': { type: 'success', text: '已认证' },
    'rejected': { type: 'danger', text: '已驳回' },
    'unverified': { type: 'info', text: '未认证' }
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
      apiFn: fetchRealnameList,
      apiParams: searchForm,
      columnsFactory: () => [
        { type: 'index', width: 60, label: '序号' },
        {
          prop: 'user.username',
          label: '用户名',
          width: 150,
          formatter: (row: Realname) => row.user?.username || '-'
        },
        {
          prop: 'type',
          label: '类型',
          width: 100,
          formatter: (row: Realname) => {
            return row.type === 'personal' ? '个人' : '企业'
          }
        },
        {
          prop: 'info',
          label: '认证信息',
          minWidth: 200,
          formatter: (row: Realname) => {
            if (row.type === 'personal') {
              return h('div', [
                h('div', `姓名: ${row.personal_name || '-'}`),
                h('div', `身份证: ${row.personal_id_card_no || '-'}`)
              ])
            } else {
              return h('div', [
                h('div', `企业: ${row.company_name || '-'}`),
                h('div', `信用代码: ${row.credit_code || '-'}`)
              ])
            }
          }
        },
        {
          prop: 'status',
          label: '状态',
          width: 100,
          formatter: (row: Realname) => {
            const config = STATUS_CONFIG[row.status] || { type: 'info', text: row.status }
            return h(ElTag, { type: config.type as any }, () => config.text)
          }
        },
        {
          prop: 'submitted_at',
          label: '提交时间',
          width: 180,
          formatter: (row: Realname) => row.submitted_at ? new Date(row.submitted_at).toLocaleString() : '-'
        },
        {
          prop: 'operation',
          label: '操作',
          width: 150,
          fixed: 'right',
          formatter: (row: Realname) => {
            if (row.status === 'pending') {
              return h(ElButton, {
                type: 'primary',
                size: 'small',
                onClick: () => openAuditDialog(row)
              }, () => '审核')
            }
            return h(ElButton, {
              type: 'default',
              size: 'small',
              onClick: () => openAuditDialog(row)
            }, () => '查看')
          }
        }
      ]
    }
  })

  const handleSearch = () => {
    Object.assign(searchParams, searchForm)
    getData()
  }

  const resetSearch = () => {
    searchForm.status = undefined
    searchForm.type = undefined
    searchForm.name = undefined
    resetSearchParams()
  }

  const openAuditDialog = (row: Realname) => {
    currentAuditData.value = row
    auditDialogVisible.value = true
  }

  const handleAuditSubmit = async (result: { passed: boolean, reason?: string }) => {
    if (!currentAuditData.value) return
    
    try {
      if (result.passed) {
        await verifyRealname(currentAuditData.value.id)
        ElMessage.success('审核通过')
      } else {
        await rejectRealname(currentAuditData.value.id, result.reason || '')
        ElMessage.success('已驳回')
      }
      auditDialogVisible.value = false
      refreshData()
    } catch (error: any) {
      ElMessage.error(error.message || '操作失败')
    }
  }
</script>

<style scoped>
.realname-page {
  padding: 20px;
}
</style>
