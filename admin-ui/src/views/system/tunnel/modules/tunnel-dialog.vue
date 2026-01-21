<template>
  <ElDialog
    :model-value="visible"
    :title="type === 'add' ? '新增隧道' : '编辑隧道'"
    width="600px"
    @update:model-value="handleVisibleChange"
    @close="handleClose"
  >
    <ElForm ref="formRef" :model="formData" :rules="rules" label-width="100px">
      <ElFormItem label="隧道名称" prop="name">
        <ElInput v-model="formData.name" placeholder="请输入隧道名称" />
      </ElFormItem>
      
      <ElFormItem label="所属节点" prop="node_id">
        <ElSelect v-model="formData.node_id" placeholder="请选择节点" class="w-full">
          <ElOption
            v-for="node in availableNodes"
            :key="node.id"
            :label="node.name + ' (' + node.address + ')'"
            :value="node.id"
          />
        </ElSelect>
      </ElFormItem>

      <ElFormItem label="协议类型" prop="type">
        <ElSelect v-model="formData.type" placeholder="请选择协议" class="w-full">
          <ElOption label="TCP" value="tcp" />
          <ElOption label="UDP" value="udp" />
          <ElOption label="HTTP" value="http" />
        </ElSelect>
      </ElFormItem>

      <ElFormItem label="本地端口" prop="local_port">
        <ElInputNumber v-model="formData.local_port" :min="1" :max="65535" class="w-full" />
        <div class="text-gray-400 text-xs mt-1">客户端本地服务监听的端口</div>
      </ElFormItem>

      <ElFormItem label="远程端口" prop="remote_port" v-if="formData.type !== 'http'">
        <ElInputNumber v-model="formData.remote_port" :min="1" :max="65535" class="w-full" />
        <div class="text-gray-400 text-xs mt-1">服务端暴露的端口</div>
      </ElFormItem>

      <ElFormItem label="绑定域名" prop="domain" v-if="formData.type === 'http'">
        <ElInput v-model="formData.domain" placeholder="example.com" />
      </ElFormItem>

      <ElFormItem label="状态" prop="status">
        <ElSwitch
          v-model="formData.status"
          active-value="active"
          inactive-value="disabled"
          active-text="启用"
          inactive-text="禁用"
        />
      </ElFormItem>
    </ElForm>
    <template #footer>
      <ElButton @click="handleClose">取消</ElButton>
      <ElButton type="primary" :loading="loading" @click="handleSubmit">确定</ElButton>
    </template>
  </ElDialog>
</template>

<script setup lang="ts">
  import { ref, watch, reactive, onMounted } from 'vue'
  import { ElForm } from 'element-plus'
  import type { FormInstance, FormRules } from 'element-plus'
  import { DialogType } from '@/types'
  import { getAvailableNodes } from '@/api/node'

  const props = defineProps<{
    visible: boolean
    type: DialogType
    data?: any
  }>()

  const emit = defineEmits(['update:visible', 'submit'])

  const formRef = ref<FormInstance>()
  const loading = ref(false)
  const availableNodes = ref<any[]>([])

  const formData = reactive({
    name: '',
    node_id: undefined,
    type: 'tcp',
    local_ip: '127.0.0.1',
    local_port: 8080,
    remote_port: 0,
    domain: '',
    status: 'active'
  })

  const rules = reactive<FormRules>({
    name: [{ required: true, message: '请输入名称', trigger: 'blur' }],
    node_id: [{ required: true, message: '请选择节点', trigger: 'change' }],
    type: [{ required: true, message: '请选择类型', trigger: 'change' }],
    local_port: [{ required: true, message: '请输入本地端口', trigger: 'blur' }],
    remote_port: [{ required: true, message: '请输入远程端口', trigger: 'blur' }]
  })

  // 获取可用节点
  onMounted(async () => {
    try {
      const res = await getAvailableNodes() as any
      availableNodes.value = res.data || []
    } catch (e) {
      console.error(e)
    }
  })

  watch(
    () => props.visible,
    (val) => {
      if (val) {
        if (props.type === 'edit' && props.data) {
          // 只复制需要的字段，避免污染 formData
          formData.name = props.data.name
          formData.node_id = props.data.node_id
          formData.type = props.data.type
          formData.local_ip = props.data.local_ip
          formData.local_port = props.data.local_port
          formData.remote_port = props.data.remote_port
          formData.domain = props.data.domain
          formData.status = props.data.status
        } else {
          formRef.value?.resetFields()
          Object.assign(formData, {
            name: '',
            node_id: undefined,
            type: 'tcp',
            local_ip: '127.0.0.1',
            local_port: 8080,
            remote_port: 0,
            domain: '',
            status: 'active'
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
