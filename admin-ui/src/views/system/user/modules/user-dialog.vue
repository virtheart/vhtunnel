<template>
  <ElDrawer
    v-model="dialogVisible"
    :title="dialogType === 'add' ? '添加用户' : '编辑用户'"
    size="600px"
    direction="rtl"
    destroy-on-close
  >
    <div class="user-drawer-content">
      <div class="user-header mb-6 flex items-center" v-if="dialogType === 'edit'">
        <ElAvatar :size="64" :src="userData?.avatar || 'https://cube.elemecdn.com/3/7c/3ea6beec64369c2642b92c6726f1epng.png'" />
        <div class="ml-4">
          <h3 class="text-lg font-bold">{{ userData?.username }}</h3>
          <p class="text-gray-500 text-sm">{{ userData?.email }}</p>
        </div>
      </div>

      <ElTabs v-model="activeTab" class="user-tabs">
        <ElTabPane label="基本信息" name="basic">
          <ElForm ref="formRef" :model="formData" :rules="rules" label-width="80px" label-position="top">
            <ElRow :gutter="20">
              <ElCol :span="12">
                <ElFormItem label="用户名" prop="username">
                  <ElInput v-model="formData.username" placeholder="请输入用户名" :disabled="dialogType === 'edit'" />
                </ElFormItem>
              </ElCol>
              <ElCol :span="12">
                <ElFormItem label="邮箱" prop="email">
                  <ElInput v-model="formData.email" placeholder="请输入邮箱" />
                </ElFormItem>
              </ElCol>
            </ElRow>

            <ElRow :gutter="20">
              <ElCol :span="12">
                <ElFormItem label="角色" prop="type">
                  <ElSelect v-model="formData.type" class="w-full">
                    <ElOption label="管理员" value="admin" />
                    <ElOption label="用户" value="user" />
                  </ElSelect>
                </ElFormItem>
              </ElCol>
              <ElCol :span="12">
                <ElFormItem label="状态" prop="status">
                  <ElSelect v-model="formData.status" class="w-full">
                    <ElOption label="正常" value="active" />
                    <ElOption label="禁用" value="disabled" />
                  </ElSelect>
                </ElFormItem>
              </ElCol>
            </ElRow>

            <ElRow :gutter="20">
              <ElCol :span="12">
                <ElFormItem label="手机号" prop="mobile">
                  <ElInput v-model="formData.mobile" placeholder="请输入手机号" />
                </ElFormItem>
              </ElCol>
              <ElCol :span="12">
                <ElFormItem label="昵称" prop="nickname">
                  <ElInput v-model="formData.nickname" placeholder="请输入昵称" />
                </ElFormItem>
              </ElCol>
            </ElRow>
          </ElForm>
        </ElTabPane>

        <ElTabPane label="个人资料" name="profile">
          <ElForm :model="formData" label-width="80px" label-position="top">
            <ElRow :gutter="20">
              <ElCol :span="12">
                <ElFormItem label="性别" prop="gender">
                  <ElSelect v-model="formData.gender" placeholder="请选择" class="w-full">
                    <ElOption label="男" value="male" />
                    <ElOption label="女" value="female" />
                    <ElOption label="保密" value="secret" />
                  </ElSelect>
                </ElFormItem>
              </ElCol>
              <ElCol :span="12">
                <ElFormItem label="生日" prop="birthday">
                  <ElDatePicker
                    v-model="formData.birthday"
                    type="date"
                    placeholder="选择日期"
                    style="width: 100%"
                    value-format="YYYY-MM-DD"
                  />
                </ElFormItem>
              </ElCol>
            </ElRow>

            <div class="address-group border rounded p-3 mb-4 bg-gray-50">
              <p class="text-sm font-medium mb-3 text-gray-700">所在地区</p>
              <ElRow :gutter="10">
                <ElCol :span="8">
                  <ElFormItem prop="country" label-width="0">
                    <ElInput v-model="formData.country" placeholder="国家" />
                  </ElFormItem>
                </ElCol>
                <ElCol :span="8">
                  <ElFormItem prop="province" label-width="0">
                    <ElInput v-model="formData.province" placeholder="省份" />
                  </ElFormItem>
                </ElCol>
                <ElCol :span="8">
                  <ElFormItem prop="city" label-width="0">
                    <ElInput v-model="formData.city" placeholder="城市" />
                  </ElFormItem>
                </ElCol>
              </ElRow>
              <ElFormItem prop="address" label-width="0" class="mt-2 mb-0">
                <ElInput v-model="formData.address" placeholder="详细地址" />
              </ElFormItem>
            </div>

            <ElFormItem label="备注" prop="remark">
              <ElInput v-model="formData.remark" type="textarea" :rows="3" placeholder="请输入备注信息" />
            </ElFormItem>
          </ElForm>
        </ElTabPane>
        
        <ElTabPane label="其他信息" name="other" v-if="dialogType === 'edit'">
           <ElDescriptions :column="1" border>
            <ElDescriptionsItem label="注册IP">{{ userData?.register_ip || '-' }}</ElDescriptionsItem>
            <ElDescriptionsItem label="最后登录IP">{{ userData?.last_login_ip || '-' }}</ElDescriptionsItem>
            <ElDescriptionsItem label="最后登录时间">{{ userData?.last_login_at ? new Date(userData.last_login_at).toLocaleString() : '-' }}</ElDescriptionsItem>
            <ElDescriptionsItem label="创建时间">{{ userData?.created_at ? new Date(userData.created_at).toLocaleString() : '-' }}</ElDescriptionsItem>
            <ElDescriptionsItem label="更新时间">{{ userData?.updated_at ? new Date(userData.updated_at).toLocaleString() : '-' }}</ElDescriptionsItem>
          </ElDescriptions>
        </ElTabPane>
      </ElTabs>
    </div>

    <template #footer>
      <div class="flex justify-end">
        <ElButton @click="dialogVisible = false">取消</ElButton>
        <ElButton type="primary" @click="handleSubmit">保存</ElButton>
      </div>
    </template>
  </ElDrawer>
</template>

<script setup lang="ts">
  import type { FormInstance, FormRules } from 'element-plus'

  interface Props {
    visible: boolean
    type: string
    userData?: any
  }

  interface Emits {
    (e: 'update:visible', value: boolean): void
    (e: 'submit', data: any): void
  }

  const props = defineProps<Props>()
  const emit = defineEmits<Emits>()

  // 抽屉显示控制
  const dialogVisible = computed({
    get: () => props.visible,
    set: (value) => emit('update:visible', value)
  })

  const dialogType = computed(() => props.type)
  const activeTab = ref('basic')

  // 表单实例
  const formRef = ref<FormInstance>()

  // 表单数据
  const formData = reactive({
    username: '',
    email: '',
    nickname: '',
    mobile: '',
    type: 'user',
    status: 'active',
    gender: '',
    birthday: '',
    country: '',
    province: '',
    city: '',
    address: '',
    remark: ''
  })

  // 表单验证规则
  const rules: FormRules = {
    username: [
      { required: true, message: '请输入用户名', trigger: 'blur' },
      { min: 2, max: 20, message: '长度在 2 到 20 个字符', trigger: 'blur' }
    ],
    email: [
      { required: true, message: '请输入邮箱', trigger: 'blur' },
      { type: 'email', message: '请输入正确的邮箱格式', trigger: 'blur' }
    ],
    type: [{ required: true, message: '请选择角色', trigger: 'blur' }],
    status: [{ required: true, message: '请选择状态', trigger: 'blur' }]
  }

  /**
   * 初始化表单数据
   */
  const initFormData = () => {
    const isEdit = props.type === 'edit' && props.userData
    const row = props.userData

    Object.assign(formData, {
      username: isEdit && row ? row.username || '' : '',
      email: isEdit && row ? row.email || '' : '',
      nickname: isEdit && row ? row.nickname || '' : '',
      mobile: isEdit && row ? row.mobile || '' : '',
      type: isEdit && row ? row.type || 'user' : 'user',
      status: isEdit && row ? row.status || 'active' : 'active',
      gender: isEdit && row ? row.gender || '' : '',
      birthday: isEdit && row ? row.birthday || '' : '',
      country: isEdit && row ? row.country || '' : '',
      province: isEdit && row ? row.province || '' : '',
      city: isEdit && row ? row.city || '' : '',
      address: isEdit && row ? row.address || '' : '',
      remark: isEdit && row ? row.remark || '' : ''
    })
    
    // 重置 Tab
    activeTab.value = 'basic'
  }

  /**
   * 监听抽屉状态变化
   */
  watch(
    () => [props.visible, props.type, props.userData],
    ([visible]) => {
      if (visible) {
        initFormData()
        nextTick(() => {
          formRef.value?.clearValidate()
        })
      }
    },
    { immediate: true }
  )

  /**
   * 提交表单
   */
  const handleSubmit = async () => {
    if (!formRef.value) return

    await formRef.value.validate((valid) => {
      if (valid) {
        const submitData = { ...formData }
        emit('submit', submitData)
      } else {
        // 如果校验失败且不在当前 Tab，切换过去（简单处理：切回基础信息）
        activeTab.value = 'basic'
      }
    })
  }
</script>

<style scoped>
.user-tabs :deep(.el-tabs__nav-wrap::after) {
  height: 1px;
}
</style>