<template>
  <div class="w-full h-full p-0 bg-transparent border-none shadow-none">
    <div class="art-card-sm p-6">
      <h1 class="text-xl font-normal border-b border-g-300 pb-3">注销账号</h1>

      <div class="mt-4 text-sm text-g-700 leading-6">
        <div>提交后需要管理员审核。</div>
        <div>审核通过后账号进入 7 天冷却期，期间无法登录；到期后将物理删除账号及关联数据。</div>
      </div>

      <ElDivider class="my-5" />

      <template v-if="currentRequest">
        <ElAlert
          v-if="currentRequest.status === 'pending'"
          type="warning"
          :closable="false"
          title="已提交注销申请，等待管理员审核"
          class="mb-4"
        />
        <ElAlert
          v-else-if="currentRequest.status === 'approved'"
          type="error"
          :closable="false"
          title="注销申请已通过审核，账号处于注销中"
          class="mb-4"
        />
        <ElAlert
          v-else-if="currentRequest.status === 'rejected'"
          type="info"
          :closable="false"
          title="注销申请已被驳回"
          class="mb-4"
        >
          <template #default>
            <div class="text-sm">原因：{{ currentRequest.admin_note || '-' }}</div>
          </template>
        </ElAlert>
        <ElAlert
          v-else-if="currentRequest.status === 'revoked'"
          type="info"
          :closable="false"
          title="注销申请已撤回"
          class="mb-4"
        />

        <ElDescriptions :column="2" border size="small" class="mb-5">
          <ElDescriptionsItem label="申请状态">{{ currentRequest.status }}</ElDescriptionsItem>
          <ElDescriptionsItem label="提交时间">{{ currentRequest.created_at }}</ElDescriptionsItem>
          <ElDescriptionsItem label="审核时间">{{ currentRequest.reviewed_at || '-' }}</ElDescriptionsItem>
          <ElDescriptionsItem label="预计清理时间">{{ currentRequest.purge_at || '-' }}</ElDescriptionsItem>
        </ElDescriptions>

        <div class="flex gap-3">
          <ElButton
            v-if="currentRequest.status === 'pending' || currentRequest.status === 'approved'"
            type="warning"
            @click="handleRevoke"
          >
            撤回申请
          </ElButton>
          <ElButton type="primary" @click="refresh">刷新状态</ElButton>
        </div>

        <ElDivider class="my-6" />
      </template>

      <ElForm :model="form" label-position="top" class="max-w-2xl">
        <ElFormItem>
          <ElCheckbox v-model="form.agree_delete_tunnels">我同意删除隧道信息</ElCheckbox>
        </ElFormItem>
        <ElFormItem>
          <ElCheckbox v-model="form.agree_delete_traffic">我同意删除流量信息</ElCheckbox>
        </ElFormItem>
        <ElFormItem>
          <ElCheckbox v-model="form.agree_delete_other">我同意删除其它与账号相关的数据</ElCheckbox>
        </ElFormItem>

        <ElFormItem label="确认输入">
          <ElInput
            v-model="form.confirm_text"
            placeholder="请输入：我同意注销账号申请"
            maxlength="64"
            show-word-limit
          />
        </ElFormItem>

        <div class="flex gap-3">
          <ElButton type="danger" :loading="submitting" @click="handleSubmit" :disabled="disableSubmit">
            提交注销申请
          </ElButton>
          <ElButton @click="resetForm">重置</ElButton>
        </div>
      </ElForm>
    </div>
  </div>
</template>

<script setup lang="ts">
  import { ElMessage, ElMessageBox } from 'element-plus'
  import { getMyAccountDeletion, revokeAccountDeletion, submitAccountDeletion } from '@/api/accountDeletion'

  defineOptions({ name: 'AccountDeletion' })

  const submitting = ref(false)
  const currentRequest = ref<any | null>(null)

  const form = reactive({
    agree_delete_tunnels: false,
    agree_delete_traffic: false,
    agree_delete_other: false,
    confirm_text: ''
  })

  const disableSubmit = computed(() => {
    if (currentRequest.value && (currentRequest.value.status === 'pending' || currentRequest.value.status === 'approved')) {
      return true
    }
    return false
  })

  const refresh = async () => {
    const res = await getMyAccountDeletion()
    currentRequest.value = res || null
  }

  onMounted(() => {
    refresh()
  })

  const resetForm = () => {
    form.agree_delete_tunnels = false
    form.agree_delete_traffic = false
    form.agree_delete_other = false
    form.confirm_text = ''
  }

  const handleSubmit = async () => {
    try {
      submitting.value = true
      await submitAccountDeletion({ ...form })
      ElMessage.success('已提交注销申请')
      await refresh()
    } catch (e: any) {
      ElMessage.error(e?.message || '提交失败')
    } finally {
      submitting.value = false
    }
  }

  const handleRevoke = async () => {
    try {
      await ElMessageBox.confirm('确定撤回注销申请？', '提示', { type: 'warning' })
      await revokeAccountDeletion()
      ElMessage.success('已撤回')
      await refresh()
    } catch (e) {
    }
  }
</script>

