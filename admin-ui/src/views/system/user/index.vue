<!-- 用户管理页面 -->
<template>
  <div class="user-page art-full-height">
    <!-- 搜索栏 -->
    <UserSearch v-model="searchForm" @search="handleSearch" @reset="resetSearchParams"></UserSearch>

    <ElCard class="art-table-card" shadow="never">
      <!-- 表格头部 -->
      <ArtTableHeader v-model:columns="columnChecks" :loading="loading" @refresh="refreshData">
        <template #left>
          <ElSpace wrap>
            <ElButton @click="showDialog('add')" v-ripple>新增用户</ElButton>
          </ElSpace>
        </template>
      </ArtTableHeader>

      <!-- 表格 -->
      <ArtTable
        :loading="loading"
        :data="data"
        :columns="columns"
        :pagination="pagination"
        @selection-change="handleSelectionChange"
        @pagination:size-change="handleSizeChange"
        @pagination:current-change="handleCurrentChange"
      >
      </ArtTable>

      <!-- 用户弹窗 -->
      <UserDialog
        v-model:visible="dialogVisible"
        :type="dialogType"
        :user-data="currentUserData"
        @submit="handleDialogSubmit"
      />
    </ElCard>
  </div>
</template>

<script setup lang="ts">
  import ArtButtonTable from '@/components/core/forms/art-button-table/index.vue'
  import { useTable } from '@/hooks/core/useTable'
  import { fetchGetUserList, deleteUser as apiDeleteUser, updateUser } from '@/api/user'
  import UserSearch from './modules/user-search.vue'
  import UserDialog from './modules/user-dialog.vue'
  import { ElTag, ElMessageBox, ElImage, ElMessage } from 'element-plus'
  import { DialogType } from '@/types'

  defineOptions({ name: 'User' })

  // 弹窗相关
  const dialogType = ref<DialogType>('add')
  const dialogVisible = ref(false)
  const currentUserData = ref<any>({})

  // 选中行
  const selectedRows = ref<any[]>([])

  // 搜索表单
  const searchForm = ref({
    username: undefined,
    status: undefined
  })

  // 用户状态配置
  const USER_STATUS_CONFIG = {
    'active': { type: 'success' as const, text: '正常' },
    'disabled': { type: 'danger' as const, text: '禁用' }
  } as const

  const getUserStatusConfig = (status: string) => {
    return (
      USER_STATUS_CONFIG[status as keyof typeof USER_STATUS_CONFIG] || {
        type: 'info' as const,
        text: '未知'
      }
    )
  }

  // 用户类型配置
  const USER_TYPE_CONFIG = {
    'admin': { type: 'danger' as const, text: '管理员' },
    'user': { type: 'success' as const, text: '普通用户' },
    'free': { type: 'info' as const, text: '普通用户' }
  } as const

  const getUserTypeConfig = (type: string) => {
    return (
      USER_TYPE_CONFIG[type as keyof typeof USER_TYPE_CONFIG] || {
        type: 'info' as const,
        text: type || '未知'
      }
    )
  }

  // 性别配置
  const USER_GENDER_CONFIG = {
    'male': { text: '男', type: '' },
    'female': { text: '女', type: 'danger' },
    'secret': { text: '保密', type: 'info' }
  } as const

  const getUserGenderConfig = (gender: string) => {
    return (
      USER_GENDER_CONFIG[gender as keyof typeof USER_GENDER_CONFIG] || {
        text: '未知',
        type: 'info' as const
      }
    )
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
    // 核心配置
    core: {
      apiFn: fetchGetUserList,
      apiParams: {
        ...searchForm.value
      },
      columnsFactory: () => [
        { type: 'selection' },
        { type: 'index', width: 60, label: '序号' },
        {
          prop: 'username',
          label: '用户名',
          width: 250,
          formatter: (row: any) => {
            return h('div', { class: 'user flex-c' }, [
              h(ElImage, {
                class: 'size-9.5 rounded-md',
                src: row.avatar || 'https://cube.elemecdn.com/3/7c/3ea6beec64369c2642b92c6726f1epng.png',
                previewSrcList: [row.avatar || 'https://cube.elemecdn.com/3/7c/3ea6beec64369c2642b92c6726f1epng.png'],
                previewTeleported: true
              }),
              h('div', { class: 'ml-2' }, [
                h('p', { class: 'user-name' }, row.username),
                h('p', { class: 'email' }, row.email)
              ])
            ])
          }
        },
        {
          prop: 'nickname',
          label: '昵称',
          width: 120,
          formatter: (row: any) => row.nickname || '-'
        },
        {
          prop: 'mobile',
          label: '手机号',
          width: 120,
          formatter: (row: any) => row.mobile || '-'
        },
        {
          prop: 'gender',
          label: '性别',
          width: 80,
          formatter: (row: any) => {
            const config = getUserGenderConfig(row.gender)
            return h(ElTag, { type: config.type as any, effect: 'plain' }, () => config.text)
          }
        },
        {
          label: '地区',
          formatter: (row: any) => {
            const parts = [row.country, row.province, row.city].filter(Boolean)
            return parts.join(' ') || '-'
          }
        },
        {
          prop: 'type',
          label: '角色',
          width: 100,
          formatter: (row: any) => {
            const typeConfig = getUserTypeConfig(row.type)
            return h(ElTag, { type: typeConfig.type }, () => typeConfig.text)
          }
        },
        {
          prop: 'status',
          label: '状态',
          width: 100,
          formatter: (row: any) => {
            const statusConfig = getUserStatusConfig(row.status)
            return h(ElTag, { type: statusConfig.type }, () => statusConfig.text)
          }
        },
        {
          prop: 'last_login_ip',
          label: '登录IP',
          width: 130,
          formatter: (row: any) => row.last_login_ip || '-'
        },
        {
          prop: 'last_login_at',
          label: '最后登录',
          width: 180,
          sortable: true,
          formatter: (row: any) => row.last_login_at ? new Date(row.last_login_at).toLocaleString() : '-'
        },
        {
          prop: 'created_at',
          label: '创建日期',
          width: 180,
          sortable: true,
          formatter: (row: any) => row.created_at ? new Date(row.created_at).toLocaleString() : '-'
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
                onClick: () => handleDeleteUser(row)
              })
            ])
        }
      ]
    }
  })

  const handleSearch = (params: Record<string, any>) => {
    Object.assign(searchParams, params)
    getData()
  }

  const showDialog = (type: DialogType, row?: any): void => {
    dialogType.value = type
    currentUserData.value = row ? { ...row } : {}
    nextTick(() => {
      dialogVisible.value = true
    })
  }

  const handleDeleteUser = (row: any): void => {
    ElMessageBox.confirm(`确定要删除用户 "${row.username}" 吗？`, '删除用户', {
      confirmButtonText: '确定',
      cancelButtonText: '取消',
      type: 'error'
    }).then(async () => {
      try {
        await apiDeleteUser(row.id)
        ElMessage.success('删除成功')
        refreshData()
      } catch (error) {
        console.error('删除失败:', error)
      }
    })
  }

  const handleDialogSubmit = async (formData: any) => {
    try {
      if (dialogType.value === 'edit') {
        await updateUser(currentUserData.value.id, formData)
        ElMessage.success('更新成功')
      } else {
        // 新增逻辑需调用注册接口，此处暂略，建议在 user-dialog 中处理或添加 create API
        ElMessage.warning('新增功能请使用注册接口')
      }
      dialogVisible.value = false
      refreshData()
    } catch (error) {
      console.error('提交失败:', error)
    }
  }

  const handleSelectionChange = (selection: any[]): void => {
    selectedRows.value = selection
  }
</script>
