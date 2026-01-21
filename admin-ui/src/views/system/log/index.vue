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

      <!-- 详情弹窗 -->
      <el-dialog v-model="detailVisible" title="日志详情" width="700px">
        <el-descriptions v-if="currentLog" :column="1" border>
          <el-descriptions-item label="ID">{{ currentLog.id }}</el-descriptions-item>
          <el-descriptions-item label="操作人">
             <template v-if="logType === 'user'">{{ currentLog.user?.username }} (ID:{{ currentLog.user_id }})</template>
             <template v-else>{{ currentLog.admin?.username }} (ID:{{ currentLog.admin_id }})</template>
          </el-descriptions-item>
          <el-descriptions-item label="方法">
            <el-tag>{{ currentLog.method }}</el-tag>
          </el-descriptions-item>
          <el-descriptions-item label="路由">{{ currentLog.route }}</el-descriptions-item>
          <el-descriptions-item label="状态码">
            <el-tag :type="currentLog.status_code >= 200 && currentLog.status_code < 300 ? 'success' : 'danger'">
              {{ currentLog.status_code }}
            </el-tag>
          </el-descriptions-item>
          <el-descriptions-item label="耗时">{{ currentLog.latency_ms }}ms</el-descriptions-item>
          <el-descriptions-item label="IP">{{ currentLog.ip }}</el-descriptions-item>
          <el-descriptions-item label="User Agent">{{ currentLog.user_agent }}</el-descriptions-item>
          <el-descriptions-item label="时间">{{ new Date(currentLog.created_at).toLocaleString() }}</el-descriptions-item>
          <el-descriptions-item label="请求参数">
            <pre class="bg-gray-50 p-2 rounded text-xs overflow-auto max-h-40">{{ currentLog.params_json || '-' }}</pre>
          </el-descriptions-item>
          <el-descriptions-item label="错误信息" v-if="currentLog.error_message">
            <span class="text-red-500">{{ currentLog.error_message }}</span>
          </el-descriptions-item>
        </el-descriptions>
      </el-dialog>
    </ElCard>
  </div>
</template>

<script setup lang="ts">
  import { useTable } from '@/hooks/core/useTable'
  import { fetchAdminLogList, fetchUserLogList, Log } from '@/api/log'
  import { ElTag, ElButton, ElDialog, ElDescriptions, ElDescriptionsItem } from 'element-plus'
  import { h, reactive, ref } from 'vue'

  defineOptions({ name: 'SystemLog' })

  const logType = ref<'all' | 'user' | 'admin'>('all')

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
      apiFn: async (params: any) => {
        const apiParams = {
          ...params,
          user_id: logType.value === 'user' ? searchForm.id : undefined,
          admin_id: logType.value === 'admin' ? searchForm.id : undefined,
          from: searchForm.dateRange?.[0],
          to: searchForm.dateRange?.[1]
        }
        
        if (logType.value === 'all') {
             // Fallback to user logs if 'all' selected
             return fetchUserLogList(apiParams)
        }
        
        return logType.value === 'user' ? fetchUserLogList(apiParams) : fetchAdminLogList(apiParams)
      },
      columnsFactory: () => [
        { type: 'index', width: 60, label: '序号' },
        {
          prop: 'log_type',
          label: '日志类型',
          width: 100,
          formatter: () => {
             // Since we don't have mixed rows, we use the current filter
             return h(ElTag, { type: logType.value === 'admin' ? 'danger' : 'primary' }, 
                () => logType.value === 'admin' ? '管理员' : '用户')
          }
        },
        {
          prop: 'operator',
          label: '操作人',
          width: 180,
          formatter: (row: Log) => {
             if (logType.value === 'user' || logType.value === 'all') {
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
          prop: 'latency_ms',
          label: '耗时',
          width: 100,
          formatter: (row: Log) => `${row.latency_ms}ms`
        },
        {
          prop: 'created_at',
          label: '时间',
          width: 180,
          formatter: (row: Log) => new Date(row.created_at).toLocaleString()
        },
        {
          prop: 'operation',
          label: '操作',
          width: 100,
          fixed: 'right',
          formatter: (row: Log) => h(ElButton, {
            type: 'primary',
            size: 'small',
            link: true,
            onClick: () => openDetail(row)
          }, () => '查看详情')
        }
      ]
    }
  })

  const detailVisible = ref(false)
  const currentLog = ref<Log | null>(null)

  const openDetail = (row: Log) => {
    currentLog.value = row
    detailVisible.value = true
  }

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
