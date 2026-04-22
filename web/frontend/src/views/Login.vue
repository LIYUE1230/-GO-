<template>
  <div class="login-page">
    <div class="login-bg">
      <div class="login-bg-gradient" />
      <div class="login-bg-orb login-bg-orb-1" />
      <div class="login-bg-orb login-bg-orb-2" />
      <div class="login-bg-orb login-bg-orb-3" />
      <div class="login-bg-grid" />
    </div>
    <div class="login-card">
      <div class="login-header">
        <div class="login-logo">云资源监控</div>
        <p class="login-desc">请使用账号登录系统</p>
      </div>
      <el-form :model="form" class="login-form" @submit.prevent="submit">
        <el-form-item>
          <el-input
            v-model="form.username"
            placeholder="用户名"
            size="large"
          />
        </el-form-item>
        <el-form-item>
          <el-input
            v-model="form.password"
            type="password"
            placeholder="密码"
            size="large"
            show-password
            @keyup.enter="submit"
          />
        </el-form-item>
        <el-form-item>
          <el-button
            type="primary"
            size="large"
            :loading="loading"
            class="login-btn"
            @click="submit"
          >
            登 录
          </el-button>
        </el-form-item>
      </el-form>
    </div>
  </div>
</template>

<script setup>
import { ref, reactive } from 'vue'
import { useRouter } from 'vue-router'
import { ElMessage } from 'element-plus'
import { authApi } from '../api'

const router = useRouter()
const loading = ref(false)
const form = reactive({ username: '', password: '' })

function submit() {
  if (!form.username?.trim()) {
    ElMessage.warning('请输入用户名')
    return
  }
  if (!form.password) {
    ElMessage.warning('请输入密码')
    return
  }
  loading.value = true
  authApi.login(form.username, form.password)
    .then((res) => {
      if (res.data.code === 0) {
        const token = res.data.data?.token
        if (token) {
          localStorage.setItem('token', token)
          ElMessage.success('登录成功')
          router.replace('/')
        } else {
          ElMessage.error('登录异常')
        }
      } else {
        ElMessage.error(res.data.msg || '登录失败')
      }
    })
    .catch(() => ElMessage.error('请求失败'))
    .finally(() => { loading.value = false })
}
</script>

<style scoped>
.login-page {
  min-height: 100vh;
  display: flex;
  align-items: center;
  justify-content: center;
  position: relative;
  overflow: hidden;
}

.login-bg {
  position: absolute;
  inset: 0;
  background: #f4f7fa;
}

.login-bg-gradient {
  position: absolute;
  inset: 0;
  background: linear-gradient(135deg, #e9d5ff 0%, #bee3f8 40%, #e9d5ff 70%, #c3dafe 100%);
  background-size: 400% 400%;
  animation: loginGradient 15s ease infinite;
}

.login-bg-orb {
  position: absolute;
  border-radius: 50%;
  filter: blur(80px);
  opacity: 0.35;
  animation: loginOrb 20s ease-in-out infinite;
}

.login-bg-orb-1 {
  width: 400px;
  height: 400px;
  background: #7928ca;
  top: -100px;
  left: -100px;
  animation-delay: 0s;
}

.login-bg-orb-2 {
  width: 300px;
  height: 300px;
  background: #3182ce;
  bottom: -50px;
  right: 10%;
  animation-delay: -7s;
}

.login-bg-orb-3 {
  width: 250px;
  height: 250px;
  background: #805ad5;
  top: 50%;
  left: 60%;
  animation-delay: -14s;
}

.login-bg-grid {
  position: absolute;
  inset: 0;
  background-image: radial-gradient(rgba(121, 40, 202, 0.06) 1px, transparent 1px);
  background-size: 32px 32px;
}

@keyframes loginGradient {
  0%, 100% { background-position: 0% 50%; }
  50% { background-position: 100% 50%; }
}

@keyframes loginOrb {
  0%, 100% { transform: translate(0, 0) scale(1); }
  33% { transform: translate(30px, -20px) scale(1.05); }
  66% { transform: translate(-20px, 30px) scale(0.95); }
}

.login-card {
  position: relative;
  z-index: 1;
  width: 420px;
  padding: 48px 44px;
  background: rgba(255, 255, 255, 0.98);
  border-radius: var(--radius-xl);
  box-shadow: 0 25px 50px -12px rgba(121, 40, 202, 0.15), 0 0 0 1px rgba(255, 255, 255, 0.8);
  backdrop-filter: blur(12px);
}

.login-header {
  text-align: center;
  margin-bottom: 40px;
}

.login-logo {
  font-size: 24px;
  font-weight: 700;
  color: var(--color-primary);
  margin-bottom: 8px;
  letter-spacing: -0.02em;
}

.login-desc {
  font-size: 14px;
  color: var(--color-text-tertiary);
}

.login-form :deep(.el-form-item) {
  margin-bottom: 24px;
}

.login-form :deep(.el-input__wrapper) {
  border-radius: var(--radius-md);
}

.login-btn {
  width: 100%;
  height: 44px;
  border-radius: var(--radius-md);
  font-weight: 600;
}
</style>
