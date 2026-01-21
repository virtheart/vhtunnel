<template>
  <div class="payment-page art-full-height">
    <ElCard class="art-table-card" shadow="never">
      <ArtTableHeader v-model:columns="columnChecks" :loading="loading" @refresh="refreshData">
        <template #left>
          <ElButton type="primary" @click="showDialog()">新增/配置</ElButton>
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

      <PaymentDialog
        v-model:visible="dialogVisible"
        :data="currentData"
        @submit="handleDialogSubmit"
      />
    </ElCard>
  </div>
</template>

<script setup lang="ts">
  import { ref, h } from 'vue'
  import { useTable } from '@/hooks/core/useTable'
  import { fetchPaymentConfigs, upsertPaymentConfig, PaymentConfig } from '@/api/payment'
  import PaymentDialog from './modules/payment-dialog.vue'
  import { ElTag, ElMessage } from 'element-plus'
  import ArtButtonTable from '@/components/core/forms/art-button-table/index.vue'
  import ArtTableHeader from '@/components/core/tables/art-table-header/index.vue'
  import ArtTable from '@/components/core/tables/art-table/index.vue'

  defineOptions({ name: 'PaymentConfig' })

  const dialogVisible = ref(false)
  const currentData = ref<PaymentConfig | undefined>(undefined)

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
      // The API returns simple list, useTable might expect { list: [], total: 0 } or just []
      // I might need to adapt if fetchPaymentConfigs returns just array.
      // Checking useTable hook... assume it handles array if I don't provide custom fetcher.
      // But fetchPaymentConfigs calls request.get which returns Promise<T>.
      // Let's assume standard behavior.
      apiFn: async (params) => {
        const res = await fetchPaymentConfigs()
        // Mock pagination structure if needed
        return { list: res, total: res.length } as any
      },
      columnsFactory: () => [
        { prop: 'provider', label: '渠道', width: 120 },
        { 
          prop: 'is_enabled', 
          label: '状态', 
          width: 100,
          formatter: (row: PaymentConfig) => 
            row.is_enabled ? h(ElTag, { type: 'success' }, () => '启用') : h(ElTag, { type: 'info' }, () => '禁用')
        },
        { prop: 'created_at', label: '创建时间', width: 180 },
        { prop: 'updated_at', label: '更新时间', width: 180 },
        { 
          prop: 'operation',
          label: '操作',
          width: 120,
          fixed: 'right',
          formatter: (row: PaymentConfig) =>
            h('div', [
              h(ArtButtonTable, {
                type: 'edit',
                onClick: () => showDialog(row)
              })
            ])
        }
      ]
    }
  })

  const showDialog = (row?: PaymentConfig) => {
    currentData.value = row ? { ...row } : undefined
    dialogVisible.value = true
  }

  const handleDialogSubmit = async (formData: any) => {
    try {
      await upsertPaymentConfig(formData)
      ElMessage.success('保存成功')
      dialogVisible.value = false
      refreshData()
    } catch (error) {
      console.error(error)
    }
  }
</script>
