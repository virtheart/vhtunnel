<template>
  <div class="membership-page art-full-height">
    <ElCard class="art-table-card" shadow="never">
      <ArtTableHeader v-model:columns="columnChecks" :loading="loading" @refresh="refreshData">
        <template #left>
          <ElButton type="primary" @click="showDialog('add')">新增套餐</ElButton>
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

      <PlanDialog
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
  import { fetchPlanList, createPlan, updatePlan, deletePlan, MembershipPlan } from '@/api/membership'
  import PlanDialog from './modules/plan-dialog.vue'
  import { ElTag, ElMessageBox, ElMessage } from 'element-plus'
  import { DialogType } from '@/types'
  import ArtButtonTable from '@/components/core/forms/art-button-table/index.vue'
  import ArtTableHeader from '@/components/core/tables/art-table-header/index.vue'
  import ArtTable from '@/components/core/tables/art-table/index.vue'

  defineOptions({ name: 'MembershipPlan' })

  const dialogType = ref<DialogType>('add')
  const dialogVisible = ref(false)
  const currentData = ref<MembershipPlan | undefined>(undefined)

  const formatPrice = (price: number) => {
    return price === 0 ? '免费' : `¥${(price / 100).toFixed(2)}`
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
      apiFn: fetchPlanList,
      columnsFactory: () => [
        { prop: 'id', label: 'ID', width: 60 },
        { prop: 'name', label: '套餐名称', minWidth: 120 },
        { 
          prop: 'price', 
          label: '价格', 
          width: 100,
          formatter: (row: MembershipPlan) => formatPrice(row.price)
        },
        { prop: 'max_tunnels', label: '最大隧道数', width: 120 },
        { prop: 'max_total_concurrency', label: '总并发', width: 100 },
        { prop: 'max_tunnel_concurrency', label: '单隧道并发', width: 100 },
        {
          prop: 'is_default',
          label: '默认',
          width: 80,
          formatter: (row: MembershipPlan) => 
            row.is_default ? h(ElTag, { type: 'success' }, () => '是') : h(ElTag, { type: 'info' }, () => '否')
        },
        { 
          prop: 'operation',
          label: '操作',
          width: 120,
          fixed: 'right',
          formatter: (row: any) =>
            h('div', [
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

  const showDialog = (type: DialogType, row?: MembershipPlan) => {
    dialogType.value = type
    if (type === 'edit' && row) {
      currentData.value = { ...row }
    } else {
      currentData.value = undefined
    }
    dialogVisible.value = true
  }

  const handleDelete = (row: MembershipPlan) => {
    ElMessageBox.confirm(`确定删除套餐 "${row.name}" 吗？`, '提示', {
      type: 'warning'
    }).then(async () => {
      if (row.id) {
        await deletePlan(row.id)
        ElMessage.success('删除成功')
        refreshData()
      }
    })
  }

  const handleDialogSubmit = async (formData: any) => {
    try {
      if (dialogType.value === 'add') {
        await createPlan(formData)
        ElMessage.success('创建成功')
      } else {
        if (currentData.value?.id) {
          await updatePlan(currentData.value.id, formData)
          ElMessage.success('更新成功')
        }
      }
      dialogVisible.value = false
      refreshData()
    } catch (error) {
      console.error(error)
    }
  }
</script>
