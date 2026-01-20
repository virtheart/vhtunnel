<template>
  <ElDialog
    :model-value="visible"
    :title="type === 'add' ? '新增节点' : '编辑节点'"
    width="500px"
    @update:model-value="handleVisibleChange"
    @close="handleClose"
  >
    <ElForm ref="formRef" :model="formData" :rules="rules" label-width="100px">
      <ElFormItem label="节点名称" prop="name">
        <ElInput v-model="formData.name" placeholder="请输入节点名称" />
      </ElFormItem>
      <ElFormItem label="节点地址" prop="address">
        <ElInput v-model="formData.address" placeholder="请输入IP或域名" />
      </ElFormItem>
      <ElFormItem label="控制端口" prop="control_port">
        <ElInputNumber v-model="formData.control_port" :min="1" :max="65535" class="w-full" />
      </ElFormItem>
      <ElFormItem label="Token" prop="auth_token">
        <ElInput v-model="formData.auth_token" placeholder="请输入节点认证Token" show-password />
      </ElFormItem>
      <ElFormItem label="状态" prop="status">
        <ElSelect v-model="formData.status">
          <ElOption label="在线" value="online" />
          <ElOption label="离线" value="offline" />
        </ElSelect>
      </ElFormItem>
    </ElForm>
    <template #footer>
      <ElButton @click="handleClose">取消</ElButton>
      <ElButton type="primary" :loading="loading" @click="handleSubmit">确定</ElButton>
    </template>
  </ElDialog>
</template>

<script setup lang="ts">
  import { ref, watch, reactive } from 'vue'
  import { ElForm, ElMessage } from 'element-plus'
  import type { FormInstance, FormRules } from 'element-plus'
  import { DialogType } from '@/types'

  const props = defineProps<{
    visible: boolean
    type: DialogType
    data?: any
  }>()

  const emit = defineEmits(['update:visible', 'submit'])

  const formRef = ref<FormInstance>()
  const loading = ref(false)

  const formData = reactive({
    name: '',
    address: '',
    control_port: 7000,
    auth_token: '',
    status: 'offline'
  })

  const rules = reactive<FormRules>({
    name: [{ required: true, message: '请输入节点名称', trigger: 'blur' }],
    address: [{ required: true, message: '请输入节点地址', trigger: 'blur' }],
    control_port: [{ required: true, message: '请输入控制端口', trigger: 'blur' }],
    auth_token: [{ required: true, message: '请输入Token', trigger: 'blur' }]
  })

  watch(
    () => props.visible,
    (val) => {
      if (val) {
        if (props.type === 'edit' && props.data) {
          Object.assign(formData, props.data)
        } else {
          formRef.value?.resetFields()
          Object.assign(formData, {
            name: '',
            address: '',
            control_port: 7000,
            auth_token: '',
            status: 'offline'
          })
        }
      }
    }
  )

  const handleVisibleChange = (val: boolean) => {
    emit('update:visible', val)
  }

  const handleClose = () => {
    emit('update:visible', false)
  }

  const handleSubmit = async () => {
    if (!formRef.value) return
    await formRef.value.validate(async (valid) => {
      if (valid) {
        loading.value = true
        try {
          emit('submit', { ...formData })
        } finally {
          loading.value = false
        }
      }
    })
  }
</script>
