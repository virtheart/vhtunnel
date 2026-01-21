<template>
  <ElDialog
    :model-value="visible"
    title="配置支付渠道"
    width="600px"
    @update:model-value="handleVisibleChange"
    @close="handleClose"
  >
    <ElForm ref="formRef" :model="formData" :rules="rules" label-width="120px">
      <ElFormItem label="渠道标识" prop="provider">
        <ElSelect v-model="formData.provider" placeholder="请选择支付渠道" :disabled="!!data" @change="handleProviderChange">
          <ElOption label="支付宝 (Alipay)" value="alipay" />
          <ElOption label="微信支付 (WeChat)" value="wechat" />
        </ElSelect>
      </ElFormItem>
      
      <ElFormItem label="启用状态" prop="is_enabled">
        <ElSwitch v-model="formData.is_enabled" />
      </ElFormItem>

      <ElDivider content-position="left">参数配置</ElDivider>

      <!-- 支付宝配置 -->
      <template v-if="formData.provider === 'alipay'">
        <ElFormItem label="AppID" prop="alipayConfig.app_id" :rules="[{ required: true, message: '请输入 AppID', trigger: 'blur' }]">
          <ElInput v-model="formData.alipayConfig.app_id" placeholder="支付宝应用ID" />
        </ElFormItem>
        <ElFormItem label="应用私钥" prop="alipayConfig.private_key" :rules="[{ required: true, message: '请输入应用私钥', trigger: 'blur' }]">
          <ElInput v-model="formData.alipayConfig.private_key" type="textarea" :rows="3" placeholder="应用私钥 (PKCS8)" />
        </ElFormItem>
        <ElFormItem label="支付宝公钥" prop="alipayConfig.alipay_public_key" :rules="[{ required: true, message: '请输入支付宝公钥', trigger: 'blur' }]">
          <ElInput v-model="formData.alipayConfig.alipay_public_key" type="textarea" :rows="3" placeholder="支付宝公钥" />
        </ElFormItem>
        <ElFormItem label="网关地址" prop="alipayConfig.gateway">
          <ElInput v-model="formData.alipayConfig.gateway" placeholder="默认沙箱网关" />
        </ElFormItem>
      </template>

      <!-- 微信支付配置 (预留) -->
      <template v-if="formData.provider === 'wechat'">
        <ElFormItem label="AppID" prop="wechatConfig.app_id">
          <ElInput v-model="formData.wechatConfig.app_id" placeholder="微信应用ID" />
        </ElFormItem>
        <ElFormItem label="商户号 (MchID)" prop="wechatConfig.mch_id">
          <ElInput v-model="formData.wechatConfig.mch_id" placeholder="微信商户号" />
        </ElFormItem>
        <ElFormItem label="API密钥" prop="wechatConfig.api_key">
          <ElInput v-model="formData.wechatConfig.api_key" placeholder="API v3 密钥" />
        </ElFormItem>
      </template>

    </ElForm>
    <template #footer>
      <ElButton @click="handleClose">取消</ElButton>
      <ElButton type="primary" :loading="loading" @click="handleSubmit">保存</ElButton>
    </template>
  </ElDialog>
</template>

<script setup lang="ts">
  import { ref, watch, reactive } from 'vue'
  import { ElForm, ElSwitch, ElInput, ElButton, ElDialog, ElSelect, ElOption, ElDivider } from 'element-plus'
  import type { FormInstance, FormRules } from 'element-plus'
  import { PaymentConfig } from '@/api/payment'

  const props = defineProps<{
    visible: boolean
    data?: PaymentConfig
  }>()

  const emit = defineEmits(['update:visible', 'submit'])

  const formRef = ref<FormInstance>()
  const loading = ref(false)

  // 内部表单数据结构
  const formData = reactive({
    provider: 'alipay',
    is_enabled: false,
    // 分离配置以便表单绑定
    alipayConfig: {
      app_id: '',
      private_key: '',
      alipay_public_key: '',
      gateway: 'https://openapi-sandbox.dl.alipaydev.com/gateway.do',
      notify_url: '',
      return_url: ''
    },
    wechatConfig: {
      app_id: '',
      mch_id: '',
      api_key: ''
    }
  })

  const rules = reactive<FormRules>({
    provider: [{ required: true, message: '请选择渠道', trigger: 'change' }]
  })

  watch(
    () => props.visible,
    (val) => {
      if (val) {
        if (props.data) {
          formData.provider = props.data.provider
          formData.is_enabled = props.data.is_enabled
          
          try {
            const config = JSON.parse(props.data.config_json || '{}')
            if (formData.provider === 'alipay') {
              Object.assign(formData.alipayConfig, config)
            } else if (formData.provider === 'wechat') {
              Object.assign(formData.wechatConfig, config)
            }
          } catch (e) {
            console.error('解析配置失败', e)
          }
        } else {
          formRef.value?.resetFields()
          // 重置为默认
          formData.provider = 'alipay'
          formData.is_enabled = false
          formData.alipayConfig = {
            app_id: '',
            private_key: '',
            alipay_public_key: '',
            gateway: 'https://openapi-sandbox.dl.alipaydev.com/gateway.do',
            notify_url: `http://${window.location.hostname}:8080/api/v1/payments/alipay/notify`,
            return_url: ''
          }
          formData.wechatConfig = { app_id: '', mch_id: '', api_key: '' }
        }
      }
    }
  )

  const handleProviderChange = () => {
    // 切换时可做清理或默认值填充
  }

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
          // 组装最终 JSON
          let finalConfig = {}
          if (formData.provider === 'alipay') {
            finalConfig = { ...formData.alipayConfig }
          } else {
            finalConfig = { ...formData.wechatConfig }
          }

          emit('submit', { 
            provider: formData.provider,
            is_enabled: formData.is_enabled,
            config_json: JSON.stringify(finalConfig, null, 2)
          })
        } finally {
          loading.value = false
        }
      }
    })
  }
</script>
