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
      <ElFormItem label="节点IP" prop="ip">
        <ElInput v-model="formData.ip" placeholder="请输入IP地址 (可选)" />
      </ElFormItem>
      <ElFormItem label="绑定端口" prop="bind_port">
        <ElInputNumber v-model="formData.bind_port" :min="1" :max="65535" class="w-full" />
      </ElFormItem>
      <ElFormItem label="供应商" prop="provider">
        <ElSelect v-model="formData.provider" placeholder="请选择供应商" class="w-full">
          <ElOption label="阿里云 (Aliyun)" value="aliyun" />
          <ElOption label="腾讯云 (Tencent)" value="tencent" />
          <ElOption label="火山引擎 (VolcEngine)" value="volcengine" />
          <ElOption label="华为云 (Huawei)" value="huawei" />
          <ElOption label="AWS" value="aws" />
          <ElOption label="Azure" value="azure" />
          <ElOption label="Google Cloud" value="gcp" />
          <ElOption label="其他" value="other" />
        </ElSelect>
      </ElFormItem>
      <ElFormItem label="所属区域" prop="region">
        <ElInput v-model="formData.region" placeholder="例如：HK, CN-SH" />
      </ElFormItem>
      <ElFormItem label="描述" prop="description">
        <ElInput v-model="formData.description" type="textarea" placeholder="请输入节点描述" />
      </ElFormItem>
      <ElDivider content-position="left">资源限制</ElDivider>
      <div class="grid grid-cols-2 gap-4">
        <ElFormItem label="CPU限制(C)" prop="cpu_limit">
          <ElInputNumber v-model="formData.cpu_limit" :min="1" class="w-full" />
        </ElFormItem>
        <ElFormItem label="内存限制(G)" prop="memory_limit">
          <ElInputNumber v-model="formData.memory_limit" :min="1" class="w-full" />
        </ElFormItem>
        <ElFormItem label="带宽限制(M)" prop="bandwidth_limit">
          <ElInputNumber v-model="formData.bandwidth_limit" :min="1" class="w-full" />
        </ElFormItem>
        <ElFormItem label="最大隧道数" prop="max_tunnels">
          <ElInputNumber v-model="formData.max_tunnels" :min="1" class="w-full" />
        </ElFormItem>
      </div>
      <ElFormItem label="免费节点" prop="is_free_node">
        <ElSwitch v-model="formData.is_free_node" />
        <span class="ml-2 text-gray-400 text-xs">开启后允许免费用户连接</span>
      </ElFormItem>
      <!-- Token 和 状态 字段已移除，由后端自动管理 -->
    </ElForm>
    <template #footer>
      <ElButton @click="handleClose">取消</ElButton>
      <ElButton type="primary" :loading="loading" @click="handleSubmit">确定</ElButton>
    </template>
  </ElDialog>
</template>

<script setup lang="ts">
  import { ref, watch, reactive } from 'vue'
  import { ElForm, ElMessage, ElDivider, ElSwitch, ElSelect, ElOption } from 'element-plus'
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
    ip: '',
    bind_port: 7000,
    region: '',
    provider: '',
    description: '',
    cpu_limit: 2,
    memory_limit: 2,
    bandwidth_limit: 5,
    max_tunnels: 500,
    is_free_node: true
  })

  const rules = reactive<FormRules>({
    name: [{ required: true, message: '请输入节点名称', trigger: 'blur' }],
    // ip: [{ required: true, message: '请输入节点IP', trigger: 'blur' }], // IP 可选
    bind_port: [{ required: true, message: '请输入绑定端口', trigger: 'blur' }]
  })

  watch(
    () => props.visible,
    (val) => {
      if (val) {
        if (props.type === 'edit' && props.data) {
          // 编辑模式：只复制允许编辑的字段，排除系统字段（如 created_at, updated_at, id 等）
          // 避免直接 Object.assign(formData, props.data) 导致多余字段被带入提交
          formData.name = props.data.name
          formData.ip = props.data.ip
          formData.bind_port = props.data.bind_port
          formData.region = props.data.region
          formData.provider = props.data.provider
          formData.description = props.data.description
          formData.cpu_limit = props.data.cpu_limit || 2
          formData.memory_limit = props.data.memory_limit || 2
          formData.bandwidth_limit = props.data.bandwidth_limit || 5
          formData.max_tunnels = props.data.max_tunnels || 500
          formData.is_free_node = props.data.is_free_node === undefined ? true : props.data.is_free_node
        } else {
          formRef.value?.resetFields()
          Object.assign(formData, {
            name: '',
            ip: '',
            bind_port: 7000,
            region: '',
            provider: '',
            description: '',
            cpu_limit: 2,
            memory_limit: 2,
            bandwidth_limit: 5,
            max_tunnels: 500,
            is_free_node: true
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
