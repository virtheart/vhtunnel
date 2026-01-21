<template>
  <div class="node-page art-full-height">
    <ElCard class="art-table-card" shadow="never">
      <ArtTableHeader v-model:columns="columnChecks" :loading="loading" @refresh="refreshData">
        <template #left>
          <ElButton type="primary" @click="showDialog('add')">新增节点</ElButton>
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

      <NodeDialog
        v-model:visible="dialogVisible"
        :type="dialogType"
        :data="currentData"
        @submit="handleDialogSubmit"
      />
    </ElCard>
  </div>
</template>

<script setup lang="ts">
  import { ref, h } from 'vue'
  import { useTable } from '@/hooks/core/useTable'
  import { fetchNodeList, createNode, updateNode, deleteNode, getSecret } from '@/api/node'
  import NodeDialog from './modules/node-dialog.vue'
  import { ElTag, ElMessageBox, ElMessage } from 'element-plus'
  import { DialogType } from '@/types'
  import ArtButtonTable from '@/components/core/forms/art-button-table/index.vue'

  defineOptions({ name: 'Node' })

  const dialogType = ref<DialogType>('add')
  const dialogVisible = ref(false)
  const currentData = ref<any>({})

  // 节点状态配置
  const NODE_STATUS_CONFIG = {
    'online': { type: 'success' as const, text: '在线' },
    'offline': { type: 'info' as const, text: '离线' },
    'maintenance': { type: 'warning' as const, text: '维护中' }
  } as const

  const getNodeStatusConfig = (status: string) => {
    return (
      NODE_STATUS_CONFIG[status as keyof typeof NODE_STATUS_CONFIG] || {
        type: 'info' as const,
        text: '未知'
      }
    )
  }

  const showSecret = async (row: any) => {
    try {
      const res = await getSecret(row.id) as any
      const secret = res.secret
      
      ElMessageBox.alert(
        `
        <div style="text-align: left;">
          <p>节点信息如下：</p>
          <div style="background: #f5f7fa; padding: 10px; border-radius: 4px; margin-top: 10px;">
            <p><strong>server.name:</strong> ${row.name}</p>
            <p><strong>node.secret:</strong> <span style="color: #f56c6c; word-break: break-all;">${secret}</span></p>
          </div>
          <p style="margin-top: 10px; color: #909399; font-size: 12px;">请将 Secret 配置到服务端的 <code>server.yaml</code> 文件中。</p>
        </div>
        `,
        '查看 Secret',
        {
          dangerouslyUseHTMLString: true,
          confirmButtonText: '关闭',
          customStyle: { maxWidth: '500px' }
        }
      )
    } catch (error) {
      console.error(error)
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
      apiFn: fetchNodeList,
      columnsFactory: () => [
        { type: 'index', width: 60, label: '序号' },
        { prop: 'name', label: '节点名称', minWidth: 150 },
        { prop: 'ip', label: 'IP地址', minWidth: 150 },
        { prop: 'bind_port', label: '绑定端口', width: 100 },
        { prop: 'region', label: '区域', width: 100 },
        { prop: 'description', label: '描述', minWidth: 200 },
        {
          prop: 'status',
          label: '状态',
          width: 100,
          formatter: (row: any) => {
            const statusConfig = getNodeStatusConfig(row.status)
            return h(ElTag, { type: statusConfig.type }, () => statusConfig.text)
          }
        },
        { prop: 'created_at', label: '创建时间', width: 180, formatter: (row: any) => new Date(row.created_at).toLocaleString() },
        {
          prop: 'operation',
          label: '操作',
          width: 180,
          fixed: 'right',
          formatter: (row: any) =>
            h('div', [
              h(ArtButtonTable, {
                type: 'view',
                onClick: () => showSecret(row)
              }),
              h(ArtButtonTable, {
                type: 'edit',
                onClick: () => showDialog('edit', row)
              }),
              h(ArtButtonTable, {
                type: 'delete',
                onClick: () => handleDelete(row)
              })
            ])
        }
      ]
    }
  })

  const showDialog = (type: DialogType, row?: any) => {
    dialogType.value = type
    if (type === 'edit' && row) {
      currentData.value = { ...row }
    } else {
      currentData.value = {}
    }
    dialogVisible.value = true
  }

  const handleDelete = (row: any) => {
    ElMessageBox.confirm(`确定删除节点 "${row.name}" 吗？`, '提示', {
      type: 'warning'
    }).then(async () => {
      await deleteNode(row.id)
      ElMessage.success('删除成功')
      refreshData()
    })
  }

  const handleDialogSubmit = async (formData: any) => {
    try {
      if (dialogType.value === 'add') {
        const res = await createNode(formData) as any
        dialogVisible.value = false
        // 显示 Secret 弹窗
        // res 是经过拦截器处理后的数据，直接包含 id, name, secret 等字段
        ElMessageBox.alert(
          `
          <div style="text-align: left;">
            <p>节点创建成功！请将以下信息配置到服务端的 <code>server.yaml</code> 文件中：</p>
            <div style="background: #f5f7fa; padding: 10px; border-radius: 4px; margin-top: 10px;">
              <p><strong>server.name:</strong> ${res.name}</p>
              <p><strong>node.secret:</strong> <span style="color: #f56c6c; word-break: break-all;">${res.secret}</span></p>
            </div>
            <p style="margin-top: 10px; color: #909399; font-size: 12px;">注意：Secret 仅显示一次，请妥善保存！</p>
          </div>
          `,
          '节点创建成功',
          {
            dangerouslyUseHTMLString: true,
            confirmButtonText: '我知道了',
            customStyle: { maxWidth: '500px' }
          }
        )
      } else {
        await updateNode(currentData.value.id, formData)
        ElMessage.success('更新成功')
        dialogVisible.value = false
      }
      refreshData()
    } catch (error) {
      console.error(error)
    }
  }
</script>
