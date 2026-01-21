<template>
  <div class="tunnel-page art-full-height">
    <ElCard class="art-table-card" shadow="never">
      <ArtTableHeader v-model:columns="columnChecks" :loading="loading" @refresh="refreshData">
        <template #left>
          <!-- <ElButton type="primary" @click="showDialog('add')">新增隧道</ElButton> -->
        </template>
      </ArtTableHeader>

      <ArtTable
        :loading="loading"
        :data="data"
        :columns="columns"
        :pagination="pagination"
        @pagination:size-change="handleSizeChange"
        @pagination:current-change="handleCurrentChange"
      >
      </ArtTable>

      <TunnelDialog
        v-model:visible="dialogVisible"
        :type="dialogType"
        :data="currentData"
        @submit="handleDialogSubmit"
      />
      <TunnelMonitor
        v-model="monitorVisible"
        :data="currentData"
      />
    </ElCard>
  </div>
</template>

<script setup lang="ts">
  import { ref, h } from 'vue'
  import { useTable } from '@/hooks/core/useTable'
  import { fetchTunnelList, createTunnel, updateTunnel, deleteTunnel } from '@/api/tunnel'
  import TunnelDialog from './modules/tunnel-dialog.vue'
  import TunnelMonitor from './modules/tunnel-monitor.vue'
  import { ElTag, ElMessageBox, ElMessage } from 'element-plus'
  import { DialogType } from '@/types'
  import ArtButtonTable from '@/components/core/forms/art-button-table/index.vue'

  defineOptions({ name: 'Tunnel' })

  const dialogType = ref<DialogType>('add')
  const dialogVisible = ref(false)
  const monitorVisible = ref(false)
  const currentData = ref<any>({})

  // 隧道类型配置
  const TUNNEL_TYPE_CONFIG = {
    'tcp': { type: 'primary' as const, text: 'TCP' },
    'udp': { type: 'warning' as const, text: 'UDP' },
    'http': { type: 'success' as const, text: 'HTTP' }
  } as const

  const getTunnelTypeConfig = (type: string) => {
    return (
      TUNNEL_TYPE_CONFIG[type as keyof typeof TUNNEL_TYPE_CONFIG] || {
        type: 'info' as const,
        text: type ? type.toUpperCase() : '未知'
      }
    )
  }

  // 隧道在线状态配置
  const TUNNEL_ONLINE_CONFIG = {
    true: { type: 'success' as const, text: '在线' },
    false: { type: 'info' as const, text: '离线' }
  } as const

  const getTunnelOnlineConfig = (isOnline: boolean) => {
    return TUNNEL_ONLINE_CONFIG[isOnline ? 'true' : 'false']
  }

  // 隧道状态配置
  const TUNNEL_STATUS_CONFIG = {
    'active': { type: 'success' as const, text: '启用' },
    'disabled': { type: 'danger' as const, text: '禁用' }
  } as const

  const getTunnelStatusConfig = (status: string) => {
    return (
      TUNNEL_STATUS_CONFIG[status as keyof typeof TUNNEL_STATUS_CONFIG] || {
        type: 'info' as const,
        text: '未知'
      }
    )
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
      apiFn: fetchTunnelList,
      columnsFactory: () => [
        { type: 'index', width: 60, label: '序号' },
        { prop: 'name', label: '隧道名称', minWidth: 150 },
        { 
          prop: 'type', 
          label: '类型', 
          width: 80,
          formatter: (row: any) => {
            const config = getTunnelTypeConfig(row.type)
            return h(ElTag, { type: config.type }, () => config.text)
          }
        },
        { 
          prop: 'server_node', 
          label: '节点', 
          minWidth: 150,
          formatter: (row: any) => row.server_node?.name || '-'
        },
        { 
          prop: 'remote_port', 
          label: '远程访问', 
          minWidth: 180,
          formatter: (row: any) => {
            if (row.type === 'http') return row.domain
            return `${row.server_node?.ip}:${row.remote_port}`
          }
        },
        { 
          prop: 'local_port', 
          label: '本地端口', 
          width: 120,
          formatter: (row: any) => `${row.local_ip}:${row.local_port}`
        },
        {
          prop: 'is_online',
          label: '在线状态',
          width: 100,
          formatter: (row: any) => {
            const config = getTunnelOnlineConfig(row.is_online)
            return h(ElTag, { type: config.type, effect: 'dark' }, () => config.text)
          }
        },
        {
          prop: 'status',
          label: '启用状态',
          width: 100,
          formatter: (row: any) => {
            const config = getTunnelStatusConfig(row.status)
            return h(ElTag, { type: config.type }, () => config.text)
          }
        },
        { prop: 'created_at', label: '创建时间', width: 180, formatter: (row: any) => new Date(row.created_at).toLocaleString() },
        {
          prop: 'operation',
          label: '操作',
          width: 120,
          fixed: 'right',
          formatter: (row: any) =>
            h('div', [
              h(ArtButtonTable, {
                type: 'view',
                title: '流量监控',
                onClick: () => showMonitor(row)
              }),
              h(ArtButtonTable, {
                type: 'delete',
                disabled: row.is_online, // 只有离线状态才能删除
                title: row.is_online ? '在线隧道无法删除' : '删除隧道',
                onClick: () => handleDelete(row)
              })
            ])
        }
      ]
    }
  })

  const showDialog = (type: DialogType, row?: any) => {
    dialogType.value = type
    currentData.value = row ? { ...row } : {}
    dialogVisible.value = true
  }

  const showMonitor = (row: any) => {
    currentData.value = { ...row }
    monitorVisible.value = true
  }

  const handleDelete = (row: any) => {
    ElMessageBox.confirm(`确定删除隧道 "${row.name}" 吗？`, '提示', {
      type: 'warning'
    }).then(async () => {
      await deleteTunnel(row.id)
      ElMessage.success('删除成功')
      refreshData()
    })
  }

  const handleDialogSubmit = async (formData: any) => {
    try {
      if (dialogType.value === 'add') {
        await createTunnel(formData)
        ElMessage.success('创建成功')
      } else {
        await updateTunnel(currentData.value.id, formData)
        ElMessage.success('更新成功')
      }
      dialogVisible.value = false
      refreshData()
    } catch (error) {
      console.error(error)
    }
  }
</script>
