<template>
  <div class="payment-page art-full-height p-6">
    <div class="grid grid-cols-1 md:grid-cols-2 gap-6">
      <div 
        v-for="item in configList" 
        :key="item.provider" 
        class="payment-card bg-white rounded-xl border border-gray-100 p-6 relative overflow-hidden transition-all duration-300 hover:shadow-lg"
      >
        <div class="flex justify-between items-start mb-6">
          <div class="flex items-center space-x-4">
            <div class="w-12 h-12 rounded-full flex items-center justify-center bg-gray-50">
              <i v-if="item.provider === 'alipay'" class="ri-alipay-fill text-3xl text-blue-500"></i>
              <i v-else-if="item.provider === 'wechat'" class="ri-wechat-pay-fill text-3xl text-green-500"></i>
              <i v-else class="ri-bank-card-fill text-3xl text-gray-500"></i>
            </div>
            <div>
              <h3 class="text-lg font-bold text-gray-800">{{ getProviderName(item.provider) }}</h3>
              <p class="text-sm text-gray-500 mt-1">
                {{ item.is_enabled ? '已启用支付服务' : '服务未启用' }}
              </p>
            </div>
          </div>
          <ElTag :type="item.is_enabled ? 'success' : 'info'" effect="dark" class="rounded-full px-3">
            {{ item.is_enabled ? '运行中' : '未配置' }}
          </ElTag>
        </div>

        <div class="flex items-center space-x-3 mt-8">
          <ElButton 
            type="primary" 
            :icon="Edit" 
            class="flex-1 !rounded-lg" 
            @click="showDialog(item)"
          >
            配置参数
          </ElButton>
          <ElSwitch 
            v-model="item.is_enabled" 
            :loading="switchingMap[item.provider]"
            @change="val => handleSwitch(item, val)"
            style="--el-switch-on-color: #13ce66"
          />
        </div>
        
        <!-- 装饰背景 -->
        <div class="absolute -bottom-6 -right-6 w-32 h-32 rounded-full opacity-5 pointer-events-none" 
          :class="item.provider === 'alipay' ? 'bg-blue-500' : 'bg-green-500'">
        </div>
      </div>
    </div>

    <PaymentDialog
      v-model:visible="dialogVisible"
      :data="currentData"
      @submit="handleDialogSubmit"
    />
  </div>
</template>

<script setup lang="ts">
  import { ref, onMounted, reactive } from 'vue'
  import { fetchPaymentConfigs, upsertPaymentConfig, PaymentConfig } from '@/api/payment'
  import PaymentDialog from './modules/payment-dialog.vue'
  import { ElMessage, ElSwitch } from 'element-plus'
  import { Edit } from '@element-plus/icons-vue'

  defineOptions({ name: 'PaymentConfig' })

  const configList = ref<PaymentConfig[]>([])
  const dialogVisible = ref(false)
  const currentData = ref<PaymentConfig | undefined>(undefined)
  const switchingMap = reactive<Record<string, boolean>>({})

  const getProviderName = (key: string) => {
    const map: Record<string, string> = {
      alipay: '支付宝支付',
      wechat: '微信支付'
    }
    return map[key] || key
  }

  const loadData = async () => {
    try {
      const res = await fetchPaymentConfigs()
      configList.value = res || []
    } catch (e) {
      console.error(e)
    }
  }

  const showDialog = (row: PaymentConfig) => {
    currentData.value = { ...row }
    dialogVisible.value = true
  }

  const handleSwitch = async (item: PaymentConfig, val: boolean | string | number) => {
    const enabled = !!val
    switchingMap[item.provider] = true
    try {
      await upsertPaymentConfig({
        provider: item.provider,
        config_json: item.config_json,
        is_enabled: enabled
      })
      ElMessage.success(enabled ? '已启用' : '已禁用')
    } catch (e) {
      item.is_enabled = !enabled // revert
      console.error(e)
    } finally {
      switchingMap[item.provider] = false
    }
  }

  const handleDialogSubmit = async (formData: any) => {
    try {
      await upsertPaymentConfig(formData)
      ElMessage.success('保存成功')
      dialogVisible.value = false
      loadData()
    } catch (error) {
      console.error(error)
    }
  }

  onMounted(loadData)
</script>

<style scoped>
.payment-card:hover {
  transform: translateY(-4px);
}
</style>
