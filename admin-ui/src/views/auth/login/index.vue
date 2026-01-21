<!-- 登录页面 -->
<template>
  <div class="login-container relative w-full h-screen overflow-hidden bg-gray-50 dark:bg-[#0a0a0a]">
    <!-- 第一层：背景装饰层 -->
    <div class="login-left absolute inset-0 w-full h-full z-0 overflow-hidden">
      <LoginLeftView />
    </div>

    <!-- 第二层：内容层 -->
    <div class="login-right absolute inset-0 w-full h-full z-10 flex flex-col">
      <!-- 顶部工具栏 -->
      <div class="relative w-full z-20">
        <AuthTopBar />
      </div>

      <!-- 居中登录表单 -->
      <div class="flex-1 flex items-center justify-center p-4">
        <!-- 玻璃拟态卡片 -->
        <div class="login-card glass-effect relative w-full max-w-[440px] p-8 md:p-10 rounded-[20px] animate-fade-in-up">
          
          <!-- 标题区域 -->
          <div class="text-center mb-8">
            <h2 class="text-3xl font-bold text-gray-800 dark:text-white mb-2 tracking-wide">{{ $t('login.title') }}</h2>
            <p class="text-sm text-gray-500 dark:text-gray-400">{{ $t('login.subTitle') }}</p>
          </div>

          <ElForm
            ref="formRef"
            :model="formData"
            :rules="rules"
            :key="formKey"
            @keyup.enter="handleSubmit"
            class="login-form"
          >
            <!-- 用户名 -->
            <ElFormItem prop="username">
              <ElInput
                v-model.trim="formData.username"
                :placeholder="$t('login.placeholder.username')"
                class="custom-input"
                size="large"
              >
                <template #prefix>
                  <ArtSvgIcon icon="ri:user-line" class="text-gray-400 text-lg" />
                </template>
              </ElInput>
            </ElFormItem>

            <!-- 密码 -->
            <ElFormItem prop="password">
              <ElInput
                v-model.trim="formData.password"
                type="password"
                :placeholder="$t('login.placeholder.password')"
                show-password
                class="custom-input"
                size="large"
                autocomplete="off"
              >
                <template #prefix>
                  <ArtSvgIcon icon="ri:lock-line" class="text-gray-400 text-lg" />
                </template>
              </ElInput>
            </ElFormItem>

            <!-- 拖拽验证 -->
            <div class="relative mb-6">
              <div
                class="drag-verify-wrapper relative rounded-lg overflow-hidden border border-gray-200 dark:border-gray-700 transition-all duration-300"
                :class="{ 'error-shake border-red-500': !isPassing && isClickPass }"
              >
                <ArtDragVerify
                  ref="dragVerify"
                  v-model:value="isPassing"
                  :text="$t('login.sliderText')"
                  :successText="$t('login.sliderSuccessText')"
                  progressBarBg="var(--el-color-primary)"
                  :background="isDark ? '#26272F' : '#F7F7F9'"
                  handlerBg="var(--el-color-primary-light-9)"
                  :height="42"
                  textSize="14px"
                />
              </div>
              <transition name="fade-up">
                <p v-if="!isPassing && isClickPass" class="absolute left-0 -bottom-5 text-xs text-red-500">
                  {{ $t('login.placeholder.slider') }}
                </p>
              </transition>
            </div>

            <!-- 选项行 -->
            <div class="flex items-center justify-between mb-8 text-sm">
              <ElCheckbox v-model="formData.rememberPassword" class="custom-checkbox">
                {{ $t('login.rememberPwd') }}
              </ElCheckbox>
              <RouterLink :to="{ name: 'ForgetPassword' }" class="text-primary hover:text-primary-dark transition-colors">
                {{ $t('login.forgetPwd') }}
              </RouterLink>
            </div>

            <!-- 登录按钮 -->
            <ElButton
              type="primary"
              class="login-btn w-full !h-[44px] !text-base !font-medium !rounded-lg"
              :loading="loading"
              @click="handleSubmit"
              v-ripple
            >
              {{ $t('login.btnText') }}
            </ElButton>
          </ElForm>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
  import { ref, reactive, computed, watch, onMounted } from 'vue'
  import { useRouter, useRoute } from 'vue-router'
  import { storeToRefs } from 'pinia'
  import { useI18n } from 'vue-i18n'
  import { ElNotification, type FormInstance, type FormRules } from 'element-plus'
  import AppConfig from '@/config'
  import { useUserStore } from '@/store/modules/user'
  import { useSettingStore } from '@/store/modules/setting'
  import { fetchLogin } from '@/api/auth'
  import { HttpError } from '@/utils/http/error'
  import LoginLeftView from '@/components/core/views/login/LoginLeftView.vue'
  import AuthTopBar from '@/components/core/views/login/AuthTopBar.vue'

  defineOptions({ name: 'Login' })

  const settingStore = useSettingStore()
  const { isDark } = storeToRefs(settingStore)
  const { t, locale } = useI18n()
  
  const router = useRouter()
  const route = useRoute()
  const userStore = useUserStore()

  const formRef = ref<FormInstance>()
  const dragVerify = ref()
  const formKey = ref(0)
  const loading = ref(false)
  const isPassing = ref(false)
  const isClickPass = ref(false)
  const systemName = AppConfig.systemInfo.name

  // 表单数据
  const formData = reactive({
    username: '',
    password: '',
    rememberPassword: true
  })

  // 验证规则
  const rules = computed<FormRules>(() => ({
    username: [{ required: true, message: t('login.placeholder.username'), trigger: 'blur' }],
    password: [{ required: true, message: t('login.placeholder.password'), trigger: 'blur' }]
  }))

  // 监听语言切换
  watch(locale, () => {
    formKey.value++
  })

  // 预设账号（可选保留，用于开发便捷测试）
  const setupAccount = (userName: string, pwd: string) => {
    formData.username = userName
    formData.password = pwd
  }

  onMounted(() => {
    // 可以在这里做一些初始化动画触发
    // 默认填充超管账号方便测试，生产环境可移除
    setupAccount('admin', 'admin123')
  })

  // 提交登录
  const handleSubmit = async () => {
    if (!formRef.value) return

    try {
      const valid = await formRef.value.validate()
      if (!valid) return

      if (!isPassing.value) {
        isClickPass.value = true
        return
      }

      loading.value = true
      const { username, password } = formData

      // 1. 调用登录接口获取 Token
      const { accessToken, refreshToken, role } = await fetchLogin({
        userName: username,
        password
      })

      if (!accessToken) throw new Error('Login failed')

      // 验证角色权限
      if (role !== 'admin') {
        ElNotification({
          title: t('login.fail.title'),
          type: 'error',
          message: '当前账号无权访问管理后台',
          duration: 3000
        })
        throw new Error('Permission denied')
      }

      // 2. 存储 Token
      userStore.setToken(accessToken, refreshToken)

      // 3. 登录成功
      userStore.setLoginStatus(true)

      showLoginSuccessNotice()

      const redirect = route.query.redirect as string
      router.push(redirect || '/')
    } catch (error) {
      if (!(error instanceof HttpError)) {
        console.error('[Login] Unexpected error:', error)
      }
    } finally {
      loading.value = false
      resetDragVerify()
    }
  }

  const resetDragVerify = () => {
    dragVerify.value?.reset()
    isPassing.value = false
    isClickPass.value = false
  }

  const showLoginSuccessNotice = () => {
    setTimeout(() => {
      ElNotification({
        title: t('login.success.title'),
        type: 'success',
        duration: 2500,
        zIndex: 10000,
        message: `${t('login.success.message')}, ${systemName}!`
      })
    }, 500)
  }
</script>

<style lang="scss" scoped>
/* 强制背景全屏覆盖 */
:deep(.login-left-view) {
  width: 100% !important;
}

/* 玻璃拟态卡片样式 */
.glass-effect {
  background: rgba(255, 255, 255, 0.75);
  backdrop-filter: blur(20px);
  -webkit-backdrop-filter: blur(20px);
  box-shadow: 0 8px 32px rgba(0, 0, 0, 0.08);
  border: 1px solid rgba(255, 255, 255, 0.4);
  transition: all 0.3s ease;

  .dark & {
    background: rgba(30, 30, 30, 0.6);
    border: 1px solid rgba(255, 255, 255, 0.08);
    box-shadow: 0 8px 32px rgba(0, 0, 0, 0.2);
  }
}

/* 输入框样式定制 */
:deep(.custom-input .el-input__wrapper) {
  background-color: rgba(255, 255, 255, 0.5);
  box-shadow: none !important;
  border: 1px solid rgba(0, 0, 0, 0.05);
  border-radius: 8px;
  transition: all 0.3s cubic-bezier(0.4, 0, 0.2, 1);
  padding-left: 8px;
  
  .dark & {
    background-color: rgba(255, 255, 255, 0.05);
    border-color: rgba(255, 255, 255, 0.1);
  }

  &:hover {
    background-color: rgba(255, 255, 255, 0.8);
    border-color: var(--el-color-primary-light-5);
    transform: translateY(-1px);
    box-shadow: 0 4px 12px rgba(0, 0, 0, 0.05) !important;
    
    .dark & {
      background-color: rgba(255, 255, 255, 0.08);
    }
  }

  &.is-focus {
    background-color: #fff;
    border-color: var(--el-color-primary);
    box-shadow: 0 0 0 3px var(--el-color-primary-light-8) !important;
    
    .dark & {
      background-color: rgba(30, 30, 30, 0.8);
      box-shadow: 0 0 0 3px rgba(var(--el-color-primary-rgb), 0.2) !important;
    }
  }
}

/* 登录按钮样式 */
.login-btn {
  transition: all 0.3s cubic-bezier(0.4, 0, 0.2, 1);
  box-shadow: 0 4px 14px 0 rgba(var(--el-color-primary-rgb), 0.39);
  
  &:hover {
    transform: translateY(-1px);
    box-shadow: 0 6px 20px rgba(var(--el-color-primary-rgb), 0.23);
  }
  
  &:active {
    transform: translateY(1px);
  }
}

/* 动画定义 */
.animate-fade-in-up {
  animation: fadeInUp 0.8s cubic-bezier(0.4, 0, 0.2, 1) forwards;
}

@keyframes fadeInUp {
  from {
    opacity: 0;
    transform: translate3d(0, 40px, 0);
  }
  to {
    opacity: 1;
    transform: translate3d(0, 0, 0);
  }
}

/* 错误抖动 */
.error-shake {
  animation: shake 0.5s cubic-bezier(0.36, 0.07, 0.19, 0.97) both;
}

@keyframes shake {
  10%, 90% { transform: translate3d(-1px, 0, 0); }
  20%, 80% { transform: translate3d(2px, 0, 0); }
  30%, 50%, 70% { transform: translate3d(-4px, 0, 0); }
  40%, 60% { transform: translate3d(4px, 0, 0); }
}

.fade-up-enter-active,
.fade-up-leave-active {
  transition: all 0.3s ease;
}

.fade-up-enter-from,
.fade-up-leave-to {
  opacity: 0;
  transform: translateY(10px);
}
</style>
