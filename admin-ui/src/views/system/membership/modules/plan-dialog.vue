<template>
  <ElDialog
    :model-value="visible"
    :title="type === 'add' ? '新增套餐' : '编辑套餐'"
    width="500px"
    @update:model-value="handleVisibleChange"
    @close="handleClose"
  >
    <ElForm ref="formRef" :model="formData" :rules="rules" label-width="120px">
      <ElFormItem label="套餐名称" prop="name">
        <ElInput v-model="formData.name" placeholder="例如: VIP" />
      </ElFormItem>
      <ElFormItem label="价格(分)" prop="price">
        <ElInputNumber v-model="formData.price" :min="0" class="w-full" />
        <span class="ml-2 text-xs text-gray-400">0为免费, 100=1元</span>
      </ElFormItem>
      <ElFormItem label="最大隧道数" prop="max_tunnels">
        <ElInputNumber v-model="formData.max_tunnels" :min="1" class="w-full" />
      </ElFormItem>
      <ElFormItem label="总并发限制" prop="max_total_concurrency">
        <ElInputNumber v-model="formData.max_total_concurrency" :min="1" class="w-full" />
      </ElFormItem>
      <ElFormItem label="单隧道并发" prop="max_tunnel_concurrency">
        <ElInputNumber v-model="formData.max_tunnel_concurrency" :min="1" class="w-full" />
      </ElFormItem>
      <ElFormItem label="默认套餐" prop="is_default">
        <ElSwitch v-model="formData.is_default" />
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
  import { ElForm, ElSwitch } from 'element-plus'
  import type { FormInstance, FormRules } from 'element-plus'
  import { DialogType } from '@/types'
  import { MembershipPlan } from '@/api/membership'

  const props = defineProps<{
    visible: boolean
    type: DialogType
    data?: MembershipPlan
  }>()

  const emit = defineEmits(['update:visible', 'submit'])

  const formRef = ref<FormInstance>()
  const loading = ref(false)

  const formData = reactive<Omit<MembershipPlan, 'id' | 'created_at' | 'updated_at'>>({
    name: '',
    price: 0,
    max_tunnels: 3,
    max_total_concurrency: 15,
    max_tunnel_concurrency: 5,
    is_default: false
  })

  const rules = reactive<FormRules>({
    name: [{ required: true, message: '请输入套餐名称', trigger: 'blur' }],
    price: [{ required: true, message: '请输入价格', trigger: 'blur' }],
    max_tunnels: [{ required: true, message: '请输入最大隧道数', trigger: 'blur' }]
  })

  watch(
    () => props.visible,
    (val) => {
      if (val) {
        if (props.type === 'edit' && props.data) {
          Object.assign(formData, {
            name: props.data.name,
            price: props.data.price,
            max_tunnels: props.data.max_tunnels,
            max_total_concurrency: props.data.max_total_concurrency,
            max_tunnel_concurrency: props.data.max_tunnel_concurrency,
            is_default: props.data.is_default
          })
        } else {
          formRef.value?.resetFields()
          Object.assign(formData, {
            name: '',
            price: 0,
            max_tunnels: 3,
            max_total_concurrency: 15,
            max_tunnel_concurrency: 5,
            is_default: false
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
