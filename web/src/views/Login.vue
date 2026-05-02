<template>
  <div class="login-page">
    <!-- Decorative Background -->
    <div class="bg-decoration">
      <div class="circle circle-1"></div>
      <div class="circle circle-2"></div>
      <div class="circle circle-3"></div>
      <div class="grid-lines"></div>
    </div>

    <div class="login-container">
      <!-- Left Side: Brand -->
      <div class="login-brand">
        <div class="brand-logo">
          <el-icon :size="48"><EditPen /></el-icon>
        </div>
        <h1 class="brand-title">AI Blog</h1>
        <p class="brand-subtitle">智能创作 · 拥抱未来</p>

        <div class="brand-features">
          <div class="feature-item">
            <div class="feature-icon">
              <el-icon><MagicStick /></el-icon>
            </div>
            <div class="feature-content">
              <h4>AI 辅助写作</h4>
              <p>智能生成内容</p>
            </div>
          </div>

          <div class="feature-item">
            <div class="feature-icon">
              <el-icon><Document /></el-icon>
            </div>
            <div class="feature-content">
              <h4>Markdown 编辑器</h4>
              <p>流畅的写作体验</p>
            </div>
          </div>

          <div class="feature-item">
            <div class="feature-icon">
              <el-icon><Share /></el-icon>
            </div>
            <div class="feature-content">
              <h4>一键发布分享</h4>
              <p>全球内容传播</p>
            </div>
          </div>
        </div>
      </div>

      <!-- Right Side: Login Form -->
      <div class="login-form-panel">
        <div class="form-header">
          <h2 class="form-title">欢迎回来</h2>
          <p class="form-subtitle">登录以继续创作之旅</p>
        </div>

        <el-form
          ref="formRef"
          :model="form"
          :rules="rules"
          class="login-form"
          @keyup.enter="handleSubmit"
        >
          <div class="form-group">
            <label class="form-label">
              <el-icon><Message /></el-icon>
              <span>电子邮箱</span>
            </label>
            <el-input
              v-model="form.email"
              placeholder="name@example.com"
              size="large"
              class="custom-input"
            />
          </div>

          <div class="form-group">
            <label class="form-label">
              <el-icon><Lock /></el-icon>
              <span>密码</span>
            </label>
            <el-input
              v-model="form.password"
              type="password"
              placeholder="请输入密码"
              size="large"
              show-password
              class="custom-input"
            />
          </div>

          <div class="form-actions">
            <label class="remember-me">
              <input type="checkbox" />
              <span>记住我</span>
            </label>
            <a href="#" class="forgot-password">忘记密码？</a>
          </div>

          <button
            type="submit"
            class="submit-btn"
            :disabled="loading"
            @click="handleSubmit"
          >
            <span v-if="loading">登录中...</span>
            <span v-else>登录</span>
          </button>
        </el-form>

        <div class="form-footer">
          <span class="footer-text">还没有账号？</span>
          <router-link to="/register" class="footer-link">立即注册</router-link>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, reactive } from 'vue'
import { useRouter } from 'vue-router'
import { Message, Lock, EditPen, MagicStick, Document, Share } from '@element-plus/icons-vue'
import { ElMessage } from 'element-plus'
import { useUserStore } from '../stores/user'

const router = useRouter()
const userStore = useUserStore()
const formRef = ref()
const loading = ref(false)

const form = reactive({
  email: '',
  password: ''
})

const rules = {
  email: [
    { required: true, message: '请输入邮箱', trigger: 'blur' },
    { type: 'email', message: '请输入正确的邮箱格式', trigger: 'blur' }
  ],
  password: [
    { required: true, message: '请输入密码', trigger: 'blur' },
    { min: 6, message: '密码长度至少6位', trigger: 'blur' }
  ]
}

const handleSubmit = async () => {
  const valid = await formRef.value?.validate().catch(() => false)
  if (!valid) return

  loading.value = true
  try {
    await userStore.login(form)
    ElMessage.success('登录成功')
    router.push('/articles')
  } catch (error) {
    ElMessage.error(error.message || '登录失败，请检查邮箱和密码')
  } finally {
    loading.value = false
  }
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
  background: var(--color-bg-primary);
}

/* Decorative Background */
.bg-decoration {
  position: absolute;
  inset: 0;
  pointer-events: none;
  z-index: 0;
}

.circle {
  position: absolute;
  border-radius: 50%;
  background: radial-gradient(circle, rgba(0, 212, 255, 0.08) 0%, transparent 70%);
}

.circle-1 {
  width: 600px;
  height: 600px;
  top: -200px;
  right: -150px;
  animation: float 20s ease-in-out infinite;
}

.circle-2 {
  width: 400px;
  height: 400px;
  bottom: -150px;
  left: -100px;
  animation: float 25s ease-in-out infinite reverse;
}

.circle-3 {
  width: 300px;
  height: 300px;
  top: 50%;
  right: 10%;
  animation: float 22s ease-in-out infinite;
}

@keyframes float {
  0%, 100% {
    transform: translate(0, 0) scale(1);
  }
  25% {
    transform: translate(30px, -30px) scale(1.05);
  }
  50% {
    transform: translate(-20px, 20px) scale(0.95);
  }
  75% {
    transform: translate(20px, 10px) scale(1.02);
  }
}

.grid-lines {
  position: absolute;
  inset: 0;
  background-image:
    linear-gradient(rgba(0, 212, 255, 0.03) 1px, transparent 1px),
    linear-gradient(90deg, rgba(0, 212, 255, 0.03) 1px, transparent 1px);
  background-size: 60px 60px;
  animation: gridMove 30s linear infinite;
}

@keyframes gridMove {
  0% {
    background-position: 0 0;
  }
  100% {
    background-position: 60px 60px;
  }
}

/* Login Container */
.login-container {
  display: grid;
  grid-template-columns: 1fr 1fr;
  width: 1000px;
  max-width: 95vw;
  height: 650px;
  background: rgba(18, 18, 18, 0.9);
  backdrop-filter: blur(40px);
  border-radius: var(--radius-xl);
  border: 1px solid rgba(255, 255, 255, 0.05);
  box-shadow: var(--shadow-lg);
  overflow: hidden;
  position: relative;
  z-index: 1;
}

/* Brand Side */
.login-brand {
  display: flex;
  flex-direction: column;
  justify-content: center;
  padding: var(--spacing-3xl);
  background: var(--color-accent-gradient);
  position: relative;
  overflow: hidden;
}

.login-brand::before {
  content: '';
  position: absolute;
  top: 0;
  left: 0;
  right: 0;
  bottom: 0;
  background: url("data:image/svg+xml,%3Csvg width='60' height='60' viewBox='0 0 60 60' xmlns='http://www.w3.org/2000/svg'%3E%3Cg fill='none' fill-rule='evenodd'%3E%3Cg fill='%23ffffff' fill-opacity='0.1'%3E%3Cpath d='M36 34v-4h-2v4h-4v2h4v4h2v-4h4v-2h-4zm0-30V0h-2v4h-4v2h4v4h2V6h4V4h-4zM6 34v-4H4v4H0v2h4v4h2v-4h4v-2H6zM6 4V0H4v4H0v2h4v4h2V6h4V4H6z'/%3E%3C/g%3E%3C/g%3E%3C/svg%3E");
  opacity: 0.3;
}

.brand-logo {
  width: 80px;
  height: 80px;
  background: rgba(255, 255, 255, 0.2);
  border-radius: var(--radius-lg);
  display: flex;
  align-items: center;
  justify-content: center;
  color: white;
  margin-bottom: var(--spacing-xl);
  backdrop-filter: blur(10px);
}

.brand-title {
  font-size: 48px;
  font-weight: var(--font-weight-bold);
  margin: 0 0 var(--spacing-sm) 0;
  letter-spacing: -1px;
  color: white;
}

.brand-subtitle {
  font-size: var(--font-size-lg);
  margin: 0 0 var(--spacing-3xl) 0;
  color: rgba(255, 255, 255, 0.9);
  font-weight: var(--font-weight-normal);
}

.brand-features {
  display: flex;
  flex-direction: column;
  gap: var(--spacing-lg);
}

.feature-item {
  display: flex;
  align-items: flex-start;
  gap: var(--spacing-md);
  padding: var(--spacing-md);
  background: rgba(255, 255, 255, 0.1);
  border-radius: var(--radius-md);
  backdrop-filter: blur(10px);
  transition: all var(--transition-base);
}

.feature-item:hover {
  background: rgba(255, 255, 255, 0.15);
  transform: translateX(4px);
}

.feature-icon {
  width: 40px;
  height: 40px;
  background: rgba(255, 255, 255, 0.2);
  border-radius: var(--radius-md);
  display: flex;
  align-items: center;
  justify-content: center;
  color: white;
  flex-shrink: 0;
}

.feature-content h4 {
  margin: 0 0 4px 0;
  font-size: var(--font-size-sm);
  font-weight: var(--font-weight-semibold);
  color: white;
}

.feature-content p {
  margin: 0;
  font-size: var(--font-size-xs);
  color: rgba(255, 255, 255, 0.8);
}

/* Form Panel */
.login-form-panel {
  display: flex;
  flex-direction: column;
  justify-content: center;
  padding: var(--spacing-3xl);
}

.form-header {
  margin-bottom: var(--spacing-2xl);
}

.form-title {
  font-size: var(--font-size-2xl);
  font-weight: var(--font-weight-bold);
  margin: 0 0 var(--spacing-sm) 0;
  color: var(--color-text-primary);
}

.form-subtitle {
  font-size: var(--font-size-sm);
  color: var(--color-text-secondary);
  margin: 0;
  line-height: var(--line-height-relaxed);
}

.login-form {
  margin-bottom: var(--spacing-xl);
}

.form-group {
  margin-bottom: var(--spacing-lg);
}

.form-label {
  display: flex;
  align-items: center;
  gap: var(--spacing-sm);
  font-size: var(--font-size-sm);
  font-weight: var(--font-weight-medium);
  color: var(--color-text-secondary);
  margin-bottom: var(--spacing-sm);
}

.form-label .el-icon {
  color: var(--color-accent-primary);
}

.custom-input :deep(.el-input__wrapper) {
  background: var(--color-bg-tertiary);
  border: 1px solid var(--color-border);
  border-radius: var(--radius-lg);
  box-shadow: none;
  transition: all var(--transition-base);
  padding: 4px 16px;
}

.custom-input :deep(.el-input__wrapper:hover) {
  border-color: var(--color-border-hover);
  box-shadow: var(--shadow-sm);
}

.custom-input :deep(.el-input__wrapper.is-focus) {
  border-color: var(--color-accent-primary);
  box-shadow: var(--shadow-glow);
}

.form-actions {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: var(--spacing-xl);
}

.remember-me {
  display: flex;
  align-items: center;
  gap: var(--spacing-xs);
  font-size: var(--font-size-sm);
  color: var(--color-text-secondary);
  cursor: pointer;
  user-select: none;
}

.remember-me input[type="checkbox"] {
  width: 16px;
  height: 16px;
  accent-color: var(--color-accent-primary);
}

.forgot-password {
  font-size: var(--font-size-sm);
  color: var(--color-accent-primary);
  text-decoration: none;
  transition: all var(--transition-base);
}

.forgot-password:hover {
  color: var(--color-accent-secondary);
  text-decoration: underline;
}

.submit-btn {
  width: 100%;
  padding: var(--spacing-md) var(--spacing-lg);
  background: var(--color-accent-gradient);
  color: white;
  border: none;
  border-radius: var(--radius-lg);
  font-size: var(--font-size-base);
  font-weight: var(--font-weight-semibold);
  cursor: pointer;
  transition: all var(--transition-base);
  box-shadow: var(--shadow-md);
}

.submit-btn:hover:not(:disabled) {
  transform: translateY(-2px);
  box-shadow: var(--shadow-glow);
}

.submit-btn:active:not(:disabled) {
  transform: translateY(0);
}

.submit-btn:disabled {
  opacity: 0.7;
  cursor: not-allowed;
}

.form-footer {
  display: flex;
  align-items: center;
  justify-content: center;
  gap: var(--spacing-sm);
  padding-top: var(--spacing-lg);
  border-top: 1px solid var(--color-border);
}

.footer-text {
  font-size: var(--font-size-sm);
  color: var(--color-text-secondary);
}

.footer-link {
  font-size: var(--font-size-sm);
  color: var(--color-accent-primary);
  text-decoration: none;
  font-weight: var(--font-weight-medium);
  transition: all var(--transition-base);
}

.footer-link:hover {
  color: var(--color-accent-secondary);
  text-decoration: underline;
}

/* ============================================
   Responsive Design
   ============================================ */
@media (max-width: 900px) {
  .login-container {
    grid-template-columns: 1fr;
    width: 100%;
    height: auto;
    max-width: 500px;
  }

  .login-brand {
    padding: var(--spacing-2xl);
    display: none;
  }

  .login-form-panel {
    padding: var(--spacing-2xl);
  }
}

@media (max-width: 480px) {
  .brand-title {
    font-size: 36px;
  }

  .form-title {
    font-size: var(--font-size-xl);
  }

  .feature-content p {
    display: none;
  }
}
</style>
