<!-- 操作日志页面 -->
<template>
  <div class="log-page art-full-height">
    <!-- 搜索栏 -->
    <div class="mb-4 bg-white p-4 rounded-lg">
      <el-form :inline="true" :model="searchForm" class="demo-form-inline">
        <el-form-item label="日志类型">
          <el-select v-model="logType" @change="handleLogTypeChange" style="width: 120px">
            <el-option label="用户日志" value="user" />
            <el-option label="管理员日志" value="admin" />
          </el-select>
        </el-form-item>
        <el-form-item :label="logType === 'user' ? '用户ID' : '管理员ID'">
          <el-input v-model="searchForm.id" :placeholder="logType === 'user' ? '用户ID' : '管理员ID'" clearable />
        </el-form-item>
        <el-form-item label="路由">
          <el-input v-model="searchForm.route" placeholder="API路由" clearable />
        </el-form-item>
        <el-form-item label="状态码">
          <el-input v-model="searchForm.status_code" placeholder="HTTP状态码" clearable />
        </el-form-item>
        <el-form-item label="时间范围">
          <el-date-picker
            v-model="searchForm.dateRange"
            type="datetimerange"
            range-separator="至"
            start-placeholder="开始时间"
            end-placeholder="结束时间"
            value-format="YYYY-MM-DDTHH:mm:ssZ"
          />
        </el-form-item>
        <el-form-item>
          <el-button type="primary" @click="handleSearch">查询</el-button>
          <el-button @click="resetSearch">重置</el-button>
        </el-form-item>
      </el-form>
    </div>

    <ElCard class="art-table-card" shadow="never">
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
  </div>
</template>

<script setup lang="ts">
  import { useTable } from '@/hooks/core/useTable'
  import { fetchAdminLogList, fetchUserLogList, Log } from '@/api/log'
  import { ElTag } from 'element-plus'
  import { h, reactive, ref } from 'vue'

  defineOptions({ name: 'SystemLog' })

  const logType = ref<'user' | 'admin'>('user')

  // 搜索表单
  const searchForm = reactive({
    id: undefined,
    route: undefined,
    status_code: undefined,
    dateRange: [] as string[]
  })

  const {
    columns,
    data,
    loading,
    pagination,
    getData,
    searchParams,
    resetSearchParams,
    handleSizeChange,
    handleCurrentChange
  } = useTable({
    core: {
      apiFn: (params: any) => {
        const apiParams = {
          ...params,
          user_id: logType.value === 'user' ? searchForm.id : undefined,
          admin_id: logType.value === 'admin' ? searchForm.id : undefined,
          from: searchForm.dateRange?.[0],
          to: searchForm.dateRange?.[1]
        }
        return logType.value === 'user' ? fetchUserLogList(apiParams) : fetchAdminLogList(apiParams)
      },
      columnsFactory: () => [
        { type: 'index', width: 60, label: '序号' },
        {
          prop: 'operator',
          label: logType.value === 'user' ? '用户' : '管理员',
          width: 180,
          formatter: (row: Log) => {
             if (logType.value === 'user') {
                return row.user ? `${row.user.username} (ID:${row.user_id})` : `ID:${row.user_id || '-'}`
             } else {
                return row.admin ? `${row.admin.username} (ID:${row.admin_id})` : `ID:${row.admin_id || '-'}`
             }
          }
        },
        {
          prop: 'method',
          label: '方法',
          width: 80,
          formatter: (row: Log) => {
            const type = {
              'GET': 'primary',
              'POST': 'success',
              'PUT': 'warning',
              'DELETE': 'danger'
            }[row.method] || 'info'
            return h(ElTag, { type: type as any }, () => row.method)
          }
        },
        {
          prop: 'route',
          label: '路由',
          minWidth: 200
        },
        {
          prop: 'ip',
          label: 'IP',
          width: 140
        },
        {
          prop: 'status_code',
          label: '状态码',
          width: 100,
          formatter: (row: Log) => {
            const type = row.status_code >= 200 && row.status_code < 300 ? 'success' : 'danger'
            return h(ElTag, { type: type as any }, () => row.status_code)
          }
        },
        {
          prop: 'latency',
          label: '耗时',
          width: 100,
          formatter: (row: Log) => `${row.latency}ms`
        },
        {
          prop: 'created_at',
          label: '时间',
          width: 180,
          formatter: (row: Log) => new Date(row.created_at).toLocaleString()
        }
      ]
    }
  })

  const handleSearch = () => {
    Object.assign(searchParams, {
      ...searchForm,
      // 触发 apiFn 重新执行
      _t: Date.now() 
    })
    getData()
  }

  const resetSearch = () => {
    searchForm.id = undefined
    searchForm.route = undefined
    searchForm.status_code = undefined
    searchForm.dateRange = []
    resetSearchParams()
  }

  const handleLogTypeChange = () => {
    resetSearch()
    // 强制刷新列定义以更新表头
    // useTable 的 columns 是响应式的，依赖于 columnsFactory 的重新执行或手动更新
    // 这里简单触发一次查询即可，因为 formatter 内部判断了 logType
    getData()
  }
</script>

<style scoped>
.log-page {
  padding: 20px;
}
</style>
