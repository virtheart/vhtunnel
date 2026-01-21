<template>
  <el-dialog
    v-model="dialogVisible"
    :title="isAudit ? '实名认证审核' : '认证详情'"
    width="800px"
    destroy-on-close
  >
    <div v-if="data" class="audit-content">
      <!-- 基本信息 -->
      <el-descriptions title="基本信息" :column="2" border>
        <el-descriptions-item label="用户名">{{ data.user?.username }}</el-descriptions-item>
        <el-descriptions-item label="认证类型">
          <el-tag>{{ data.type === 'personal' ? '个人' : '企业' }}</el-tag>
        </el-descriptions-item>
        <el-descriptions-item label="当前状态">
          <el-tag :type="getStatusType(data.status) as any">{{ getStatusText(data.status) }}</el-tag>
        </el-descriptions-item>
        <el-descriptions-item label="提交时间">{{ formatDate(data.submitted_at) }}</el-descriptions-item>
      </el-descriptions>

      <!-- 个人/企业信息 -->
      <div class="mt-4">
        <h4 class="mb-2 font-bold">{{ data.type === 'personal' ? '个人信息' : '企业信息' }}</h4>
        <el-descriptions :column="2" border>
          <template v-if="data.type === 'personal'">
            <el-descriptions-item label="真实姓名">{{ data.personal_name }}</el-descriptions-item>
            <el-descriptions-item label="身份证号">{{ data.personal_id_card_no }}</el-descriptions-item>
          </template>
          <template v-else>
            <el-descriptions-item label="企业名称">{{ data.company_name }}</el-descriptions-item>
            <el-descriptions-item label="信用代码">{{ data.credit_code }}</el-descriptions-item>
            <el-descriptions-item label="负责人姓名">{{ data.principal_name }}</el-descriptions-item>
            <el-descriptions-item label="负责人电话">{{ data.principal_mobile }}</el-descriptions-item>
            <el-descriptions-item label="负责人身份证">{{ data.principal_id_card_no }}</el-descriptions-item>
          </template>
        </el-descriptions>
      </div>

      <!-- 证件图片 -->
      <div class="mt-4">
        <h4 class="mb-2 font-bold">证件照片</h4>
        <div class="flex gap-4 flex-wrap">
          <div v-if="data.type === 'personal'" class="img-item">
            <p>身份证正面</p>
            <el-image 
              v-if="data.personal_id_card_front_url"
              :src="data.personal_id_card_front_url" 
              :preview-src-list="[data.personal_id_card_front_url]"
              class="w-48 h-32 object-cover border rounded"
            >
              <template #error>
                <div class="image-slot">加载失败</div>
              </template>
            </el-image>
            <div v-else class="w-48 h-32 bg-gray-100 flex items-center justify-center text-gray-400">无图片</div>
          </div>
          <div v-if="data.type === 'personal'" class="img-item">
            <p>身份证反面</p>
            <el-image 
              v-if="data.personal_id_card_back_url"
              :src="data.personal_id_card_back_url" 
              :preview-src-list="[data.personal_id_card_back_url]"
              class="w-48 h-32 object-cover border rounded"
            >
              <template #error>
                <div class="image-slot">加载失败</div>
              </template>
            </el-image>
            <div v-else class="w-48 h-32 bg-gray-100 flex items-center justify-center text-gray-400">无图片</div>
          </div>
          
          <template v-if="data.type === 'company'">
            <div class="img-item">
              <p>营业执照</p>
              <el-image 
                v-if="data.business_license_url"
                :src="data.business_license_url" 
                :preview-src-list="[data.business_license_url]"
                class="w-48 h-32 object-cover border rounded"
              />
              <div v-else class="w-48 h-32 bg-gray-100 flex items-center justify-center text-gray-400">无图片</div>
            </div>
            <div class="img-item">
              <p>负责人身份证正面</p>
              <el-image 
                v-if="data.principal_id_card_front_url"
                :src="data.principal_id_card_front_url" 
                :preview-src-list="[data.principal_id_card_front_url]"
                class="w-48 h-32 object-cover border rounded"
              />
              <div v-else class="w-48 h-32 bg-gray-100 flex items-center justify-center text-gray-400">无图片</div>
            </div>
            <div class="img-item">
              <p>负责人身份证反面</p>
              <el-image 
                v-if="data.principal_id_card_back_url"
                :src="data.principal_id_card_back_url" 
                :preview-src-list="[data.principal_id_card_back_url]"
                class="w-48 h-32 object-cover border rounded"
              />
              <div v-else class="w-48 h-32 bg-gray-100 flex items-center justify-center text-gray-400">无图片</div>
            </div>
          </template>
        </div>
      </div>

      <!-- 驳回原因展示 -->
      <div v-if="data.status === 'rejected'" class="mt-4 p-4 bg-red-50 text-red-600 rounded">
        <p><strong>驳回原因:</strong> {{ data.reject_reason }}</p>
      </div>

      <!-- 审核操作区 -->
      <div v-if="isAudit" class="mt-6 pt-4 border-t">
        <el-form :model="form" label-width="80px">
          <el-form-item label="审核结果">
            <el-radio-group v-model="form.passed">
              <el-radio :label="true">通过</el-radio>
              <el-radio :label="false">驳回</el-radio>
            </el-radio-group>
          </el-form-item>
          <el-form-item label="驳回原因" v-if="form.passed === false">
            <el-input 
              v-model="form.reason" 
              type="textarea" 
              :rows="3" 
              placeholder="请输入驳回原因"
            />
          </el-form-item>
        </el-form>
      </div>
    </div>

    <template #footer>
      <span class="dialog-footer">
        <el-button @click="dialogVisible = false">关闭</el-button>
        <el-button v-if="isAudit" type="primary" @click="handleSubmit">
          提交审核
        </el-button>
      </span>
    </template>
  </el-dialog>
</template>

<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { Realname } from '@/api/realname'
import { ElMessage } from 'element-plus'

const props = defineProps<{
  visible: boolean
  data: Realname | null
}>()

const emit = defineEmits<{
  (e: 'update:visible', visible: boolean): void
  (e: 'submit', result: { passed: boolean, reason?: string }): void
}>()

const dialogVisible = computed({
  get: () => props.visible,
  set: (val) => emit('update:visible', val)
})

const isAudit = computed(() => props.data?.status === 'pending')

const form = ref({
  passed: true,
  reason: ''
})

watch(() => props.visible, (val) => {
  if (val) {
    form.value.passed = true
    form.value.reason = ''
  }
})

const getStatusType = (status: string) => {
  const map: Record<string, string> = {
    pending: 'warning',
    verified: 'success',
    rejected: 'danger'
  }
  return map[status] || 'info'
}

const getStatusText = (status: string) => {
  const map: Record<string, string> = {
    pending: '待审核',
    verified: '已认证',
    rejected: '已驳回',
    unverified: '未认证'
  }
  return map[status] || status
}

const formatDate = (str?: string) => {
  if (!str) return '-'
  return new Date(str).toLocaleString()
}

const handleSubmit = () => {
  if (form.value.passed === false && !form.value.reason) {
    ElMessage.warning('请输入驳回原因')
    return
  }
  emit('submit', { ...form.value })
}
</script>

<style scoped>
.img-item {
  text-align: center;
}
.img-item p {
  margin-bottom: 5px;
  color: #666;
  font-size: 12px;
}
.image-slot {
  display: flex;
  justify-content: center;
  align-items: center;
  width: 100%;
  height: 100%;
  background: #f5f7fa;
  color: #909399;
}
</style>
