<template>
  <ElDialog
    :model-value="visible"
    title="配置支付渠道"
    width="600px"
    @update:model-value="handleVisibleChange"
    @close="handleClose"
  >
    <ElForm ref="formRef" :model="formData" :rules="rules" label-width="100px">
      <ElFormItem label="渠道标识" prop="provider">
        <ElInput v-model="formData.provider" placeholder="例如: alipay" :disabled="!!data" />
      </ElFormItem>
      <ElFormItem label="启用状态" prop="is_enabled">
        <ElSwitch v-model="formData.is_enabled" />
      </ElFormItem>
      <ElFormItem label="配置JSON" prop="config_json">
        <ElInput 
          v-model="formData.config_json" 
          type="textarea" 
          :rows="10" 
          placeholder='{"app_id": "...", "private_key": "..."}' 
        />
      </ElFormItem>
    </ElForm>
    <template #footer>
      <ElButton @click="handleClose">取消</ElButton>
      <ElButton type="primary" :loading="loading" @click="handleSubmit">保存</ElButton>
    </template>
  </ElDialog>
</template>

<script setup lang="ts">
  import { ref, watch, reactive } from 'vue'
  import { ElForm, ElSwitch, ElInput, ElButton, ElDialog } from 'element-plus'
  import type { FormInstance, FormRules } from 'element-plus'
  import { PaymentConfig } from '@/api/payment'

  const props = defineProps<{
    visible: boolean
    data?: PaymentConfig
  }>()

  const emit = defineEmits(['update:visible', 'submit'])

  const formRef = ref<FormInstance>()
  const loading = ref(false)

  const formData = reactive({
    provider: '',
    config_json: '{}',
    is_enabled: false
  })

  const rules = reactive<FormRules>({
    provider: [{ required: true, message: '请输入渠道标识', trigger: 'blur' }],
    config_json: [{ required: true, message: '请输入配置JSON', trigger: 'blur' }]
  })

  watch(
    () => props.visible,
    (val) => {
      if (val) {
        if (props.data) {
          formData.provider = props.data.provider
          formData.config_json = props.data.config_json
          formData.is_enabled = props.data.is_enabled
        } else {
          formRef.value?.resetFields()
          Object.assign(formData, {
            provider: 'alipay',
            config_json: '{\n  "app_id": "",\n  "private_key": "",\n  "alipay_public_key": "",\n  "notify_url": "http://YOUR_DOMAIN/api/v1/payments/alipay/notify",\n  "return_url": "",\n  "gateway": "https://openapi-sandbox.dl.alipaydev.com/gateway.do"\n}',
            is_enabled: false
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
        // Validate JSON
        try {
          JSON.parse(formData.config_json)
        } catch (e) {
          alert('JSON 格式错误')
          return
        }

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
