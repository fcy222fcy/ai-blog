<template>
  <div class="layout-wrapper">
    <!-- 顶部导航 -->
    <header class="main-header" :class="{ 'scrolled': isScrolled, 'mobile-open': isMobileOpen }">
      <div class="header-container">
        <!-- Logo -->
        <div class="logo-section" @click="$router.push('/articles')">
          <div class="logo-icon">
            <el-icon :size="20"><EditPen /></el-icon>
          </div>
          <div class="logo-text-wrapper">
            <span class="logo-text">AI Blog</span>
            <span class="logo-subtitle">智能创作平台</span>
          </div>
        </div>

        <!-- Desktop Navigation -->
        <nav class="main-nav desktop-nav">
          <router-link to="/articles" class="nav-item" active-class="active">
            <el-icon><Document /></el-icon>
            <span>发现</span>
          </router-link>
          <router-link to="/write" class="nav-item" active-class="active">
            <el-icon><Edit /></el-icon>
            <span>创作</span>
          </router-link>
          <router-link to="/my-articles" class="nav-item" active-class="active">
            <el-icon><Folder /></el-icon>
            <span>我的</span>
          </router-link>
        </nav>

        <!-- Right Actions -->
        <div class="header-actions">
          <!-- Mobile Menu Toggle -->
          <button class="menu-toggle" @click="toggleMobileMenu">
            <el-icon :size="24"><Menu /></el-icon>
          </button>

          <!-- User Profile -->
          <el-dropdown v-if="userStore.isLoggedIn" trigger="click" @command="handleCommand">
            <div class="user-profile">
              <el-avatar :size="36" :icon="UserFilled" class="user-avatar" />
              <div class="user-info">
                <span class="user-name">{{ userStore.userInfo?.username }}</span>
                <span class="user-role">作者</span>
              </div>
              <el-icon class="dropdown-icon"><ArrowDown /></el-icon>
            </div>
            <template #dropdown>
              <el-dropdown-menu class="user-dropdown">
                <div class="dropdown-header">
                  <el-avatar :size="56" :icon="UserFilled" />
                  <div class="dropdown-user-info">
                    <span class="dropdown-username">{{ userStore.userInfo?.username }}</span>
                    <span class="dropdown-email">{{ userStore.userInfo?.email }}</span>
                    <span class="dropdown-role">高级会员</span>
                  </div>
                </div>
                <el-dropdown-item divided command="profile">
                  <el-icon><User /></el-icon>
                  <span>个人中心</span>
                </el-dropdown-item>
                <el-dropdown-item command="articles">
                  <el-icon><Document /></el-icon>
                  <span>我的文章</span>
                </el-dropdown-item>
                <el-dropdown-item command="settings">
                  <el-icon><Setting /></el-icon>
                  <span>设置</span>
                </el-dropdown-item>
                <el-dropdown-item divided command="logout">
                  <el-icon><SwitchButton /></el-icon>
                  <span>退出登录</span>
                </el-dropdown-item>
              </el-dropdown-menu>
            </template>
          </el-dropdown>

          <!-- Login/Register Button -->
          <template v-else>
            <router-link to="/login" class="btn btn-primary">
              登录
            </router-link>
            <router-link to="/register" class="btn btn-ghost">
              注册
            </router-link>
          </template>
        </div>
      </div>

      <!-- Mobile Navigation -->
      <nav class="mobile-nav" :class="{ 'open': isMobileOpen }">
        <div class="mobile-nav-content">
          <router-link to="/articles" class="mobile-nav-item" active-class="active" @click="closeMobileMenu">
            <el-icon><Document /></el-icon>
            <span>发现</span>
          </router-link>
          <router-link to="/write" class="mobile-nav-item" active-class="active" @click="closeMobileMenu">
            <el-icon><Edit /></el-icon>
            <span>创作</span>
          </router-link>
          <router-link to="/my-articles" class="mobile-nav-item" active-class="active" @click="closeMobileMenu">
            <el-icon><Folder /></el-icon>
            <span>我的文章</span>
          </router-link>
          <div class="mobile-nav-divider"></div>
          <router-link to="/login" class="mobile-nav-item" @click="closeMobileMenu">
            <el-icon><User /></el-icon>
            <span>登录</span>
          </router-link>
          <router-link to="/register" class="mobile-nav-item" @click="closeMobileMenu">
            <el-icon><CirclePlus /></el-icon>
            <span>注册</span>
          </router-link>
        </div>
      </nav>
    </header>

    <!-- Main Content -->
    <main class="main-content">
      <router-view v-slot="{ Component }">
        <transition name="page" mode="out-in">
          <component :is="Component" />
        </transition>
      </router-view>
    </main>

    <!-- Footer -->
    <footer class="main-footer">
      <div class="footer-content">
        <div class="footer-brand">
          <div class="logo-icon-small">
            <el-icon :size="18"><EditPen /></el-icon>
          </div>
          <div class="footer-brand-text">
            <span class="footer-title">AI Blog</span>
            <span class="footer-subtitle">智能创作平台</span>
          </div>
        </div>

        <div class="footer-links">
          <a href="#" class="footer-link">关于我们</a>
          <a href="#" class="footer-link">使用帮助</a>
          <a href="#" class="footer-link">隐私政策</a>
          <a href="#" class="footer-link">服务条款</a>
        </div>

        <div class="footer-bottom">
          <p class="footer-text">© 2024 AI Blog. All rights reserved.</p>
          <p class="footer-tech">Powered by AI · Code by Developers</p>
        </div>
      </div>
    </footer>
  </div>
</template>

<script setup>
import { ref, onMounted, onUnmounted } from 'vue'
import { useRouter } from 'vue-router'
import {
  EditPen, Document, Edit, Folder, UserFilled,
  ArrowDown, User, SwitchButton, Menu, Setting, CirclePlus
} from '@element-plus/icons-vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import { useUserStore } from '../stores/user'

const router = useRouter()
const userStore = useUserStore()
const isScrolled = ref(false)
const isMobileOpen = ref(false)
const isMobileMenuOpen = ref(false)

// 滚动监听
const handleScroll = () => {
  isScrolled.value = window.scrollY > 20
}

// 移动端菜单
const toggleMobileMenu = () => {
  isMobileMenuOpen.value = !isMobileMenuOpen.value
  document.body.style.overflow = isMobileMenuOpen.value ? 'hidden' : ''
}

const closeMobileMenu = () => {
  isMobileMenuOpen.value = false
  document.body.style.overflow = ''
}

// 点击外部关闭移动菜单
const handleClickOutside = (event) => {
  if (isMobileMenuOpen.value) {
    const menuToggle = document.querySelector('.menu-toggle')
    const mobileNav = document.querySelector('.mobile-nav')
    if (menuToggle && !menuToggle.contains(event.target) &&
        mobileNav && !mobileNav.contains(event.target)) {
      closeMobileMenu()
    }
  }
}

onMounted(() => {
  window.addEventListener('scroll', handleScroll)
  window.addEventListener('click', handleClickOutside)

  if (userStore.isLoggedIn && !userStore.userInfo) {
    userStore.getProfile()
  }
})

onUnmounted(() => {
  window.removeEventListener('scroll', handleScroll)
  window.removeEventListener('click', handleClickOutside)
  document.body.style.overflow = ''
})

const handleCommand = (command) => {
  switch (command) {
    case 'profile':
    case 'articles':
      router.push('/my-articles')
      break
    case 'settings':
      router.push('/settings')
      break
    case 'logout':
      ElMessageBox.confirm('确定要退出登录吗？', '退出登录', {
        confirmButtonText: '确定',
        cancelButtonText: '取消',
        type: 'warning',
        customClass: 'custom-message-box'
      }).then(() => {
        userStore.logout()
        ElMessage.success('已退出登录')
        router.push('/login')
      })
      break
  }
}
</script>

<style scoped>
.layout-wrapper {
  min-height: 100vh;
  display: flex;
  flex-direction: column;
  background: var(--color-bg-primary);
  color: var(--color-text-primary);
}

/* ============================================
   Header
   ============================================ */
.main-header {
  position: fixed;
  top: 0;
  left: 0;
  right: 0;
  z-index: var(--z-fixed);
  background: rgba(10, 10, 10, 0.8);
  backdrop-filter: blur(20px);
  -webkit-backdrop-filter: blur(20px);
  border-bottom: 1px solid var(--color-border);
  transition: all var(--transition-base);
}

.main-header.scrolled {
  background: rgba(10, 10, 10, 0.95);
  border-color: var(--color-border-active);
  box-shadow: var(--shadow-lg);
}

.main-header.mobile-open {
  background: rgba(10, 10, 10, 0.98);
}

.header-container {
  max-width: var(--container-max-width);
  margin: 0 auto;
  padding: 0 var(--container-padding);
  height: var(--header-height);
  display: flex;
  align-items: center;
  justify-content: space-between;
  position: relative;
}

/* Logo */
.logo-section {
  display: flex;
  align-items: center;
  gap: var(--spacing-md);
  cursor: pointer;
  transition: transform var(--transition-base);
}

.logo-section:hover {
  transform: scale(1.02);
}

.logo-icon {
  width: 40px;
  height: 40px;
  background: var(--color-accent-gradient);
  border-radius: var(--radius-lg);
  display: flex;
  align-items: center;
  justify-content: center;
  color: white;
  box-shadow: var(--shadow-glow);
}

.logo-text-wrapper {
  display: flex;
  flex-direction: column;
  line-height: 1.2;
}

.logo-text {
  font-size: var(--font-size-xl);
  font-weight: var(--font-weight-bold);
  background: var(--color-accent-gradient);
  -webkit-background-clip: text;
  -webkit-text-fill-color: transparent;
  background-clip: text;
  letter-spacing: -0.5px;
}

.logo-subtitle {
  font-size: var(--font-size-xs);
  color: var(--color-text-muted);
  font-weight: var(--font-weight-normal);
}

/* Desktop Navigation */
.main-nav {
  display: flex;
  align-items: center;
  gap: var(--spacing-sm);
}

.nav-item {
  display: flex;
  align-items: center;
  gap: var(--spacing-sm);
  padding: var(--spacing-sm) var(--spacing-lg);
  border-radius: var(--radius-lg);
  color: var(--color-text-secondary);
  text-decoration: none;
  font-size: var(--font-size-sm);
  font-weight: var(--font-weight-medium);
  transition: all var(--transition-base);
  position: relative;
  overflow: hidden;
}

.nav-item::before {
  content: '';
  position: absolute;
  top: 0;
  left: 0;
  right: 0;
  height: 100%;
  background: var(--color-accent-gradient);
  opacity: 0;
  transition: opacity var(--transition-base);
  z-index: -1;
}

.nav-item:hover {
  color: white;
  transform: translateY(-2px);
}

.nav-item.active {
  color: white;
  background: var(--color-accent-gradient);
  box-shadow: var(--shadow-glow-active);
}

.nav-item.active::before {
  opacity: 1;
}

/* Header Actions */
.header-actions {
  display: flex;
  align-items: center;
  gap: var(--spacing-sm);
}

.menu-toggle {
  display: none;
  background: transparent;
  border: none;
  color: var(--color-text-primary);
  cursor: pointer;
  padding: var(--spacing-sm);
  border-radius: var(--radius-md);
  transition: background var(--transition-base);
}

.menu-toggle:hover {
  background: var(--color-bg-tertiary);
}

/* User Profile */
.user-profile {
  display: flex;
  align-items: center;
  gap: var(--spacing-sm);
  padding: var(--spacing-sm) var(--spacing-md);
  border-radius: var(--radius-full);
  background: rgba(255, 255, 255, 0.03);
  border: 1px solid var(--color-border);
  cursor: pointer;
  transition: all var(--transition-base);
}

.user-profile:hover {
  background: rgba(255, 255, 255, 0.06);
  border-color: var(--color-border-hover);
  transform: translateY(-2px);
  box-shadow: var(--shadow-md);
}

.user-avatar {
  background: var(--color-accent-gradient);
}

.user-info {
  display: flex;
  flex-direction: column;
  line-height: 1.2;
}

.user-name {
  font-size: var(--font-size-sm);
  font-weight: var(--font-weight-medium);
  color: var(--color-text-primary);
}

.user-role {
  font-size: var(--font-size-xs);
  color: var(--color-text-muted);
  font-weight: var(--font-weight-normal);
}

.dropdown-icon {
  font-size: var(--font-size-sm);
  color: var(--color-text-muted);
  transition: transform var(--transition-base);
}

.user-profile:hover .dropdown-icon {
  transform: rotate(180deg);
  color: var(--color-accent-primary);
}

/* Buttons */
.btn-primary {
  background: var(--color-accent-gradient);
  color: white;
  padding: var(--spacing-sm) var(--spacing-lg);
  border-radius: var(--radius-lg);
  font-size: var(--font-size-sm);
  font-weight: var(--font-weight-medium);
  box-shadow: var(--shadow-md);
  transition: all var(--transition-base);
}

.btn-primary:hover {
  box-shadow: var(--shadow-glow);
  transform: translateY(-2px);
}

.btn-ghost {
  background: transparent;
  color: var(--color-text-primary);
  padding: var(--spacing-sm) var(--spacing-lg);
  border-radius: var(--radius-lg);
  font-size: var(--font-size-sm);
  font-weight: var(--font-weight-medium);
  transition: all var(--transition-base);
  border: 1px solid transparent;
}

.btn-ghost:hover {
  background: var(--color-bg-tertiary);
  border-color: var(--color-border);
}

/* ============================================
   Mobile Navigation
   ============================================ */
.mobile-nav {
  position: fixed;
  top: var(--header-height);
  left: 0;
  right: 0;
  bottom: 0;
  background: var(--color-bg-primary);
  z-index: var(--z-fixed) - 1;
  opacity: 0;
  visibility: hidden;
  transform: translateY(-20px);
  transition: all var(--transition-slow);
  overflow-y: auto;
  padding: var(--spacing-xl) var(--container-padding);
}

.mobile-nav.open {
  opacity: 1;
  visibility: visible;
  transform: translateY(0);
}

.mobile-nav-content {
  display: flex;
  flex-direction: column;
  max-width: 400px;
  margin: 0 auto;
}

.mobile-nav-item {
  display: flex;
  align-items: center;
  gap: var(--spacing-lg);
  padding: var(--spacing-lg);
  border-radius: var(--radius-lg);
  color: var(--color-text-primary);
  text-decoration: none;
  font-size: var(--font-size-base);
  font-weight: var(--font-weight-medium);
  transition: background var(--transition-base);
  border: 1px solid transparent;
}

.mobile-nav-item::before {
  content: '';
  position: absolute;
  left: 0;
  top: 0;
  bottom: 0;
  width: 3px;
  background: var(--color-accent-gradient);
  border-radius: 0 var(--radius-md) var(--radius-md) 0;
  opacity: 0;
  transition: opacity var(--transition-base);
}

.mobile-nav-item:hover,
.mobile-nav-item.active {
  background: var(--color-bg-tertiary);
  border-color: var(--color-border);
  transform: translateX(var(--spacing-sm));
}

.mobile-nav-item.active::before {
  opacity: 1;
}

.mobile-nav-divider {
  height: 1px;
  background: var(--color-border);
  margin: var(--spacing-lg) 0;
}

/* ============================================
   Main Content
   ============================================ */
.main-content {
  flex: 1;
  margin-top: var(--header-height);
  padding: var(--spacing-2xl) var(--container-padding);
  max-width: var(--container-max-width);
  width: 100%;
  margin-left: auto;
  margin-right: auto;
}

/* ============================================
   Footer
   ============================================ */
.main-footer {
  background: var(--color-bg-secondary);
  border-top: 1px solid var(--color-border);
  padding: var(--spacing-3xl) var(--container-padding);
}

.footer-content {
  max-width: var(--container-max-width);
  margin: 0 auto;
}

.footer-brand {
  display: flex;
  align-items: center;
  gap: var(--spacing-md);
  margin-bottom: var(--spacing-xl);
}

.logo-icon-small {
  width: 36px;
  height: 36px;
  background: var(--color-accent-gradient);
  border-radius: var(--radius-md);
  display: flex;
  align-items: center;
  justify-content: center;
  color: white;
}

.footer-brand-text {
  display: flex;
  flex-direction: column;
  line-height: 1.2;
}

.footer-title {
  font-size: var(--font-size-2xl);
  font-weight: var(--font-weight-bold);
  background: var(--color-accent-gradient);
  -webkit-background-clip: text;
  -webkit-text-fill-color: transparent;
  background-clip: text;
}

.footer-subtitle {
  font-size: var(--font-size-xs);
  color: var(--color-text-muted);
  font-weight: var(--font-weight-normal);
}

.footer-links {
  display: flex;
  justify-content: center;
  gap: var(--spacing-xl);
  margin-bottom: var(--spacing-xl);
  flex-wrap: wrap;
}

.footer-link {
  color: var(--color-text-secondary);
  text-decoration: none;
  font-size: var(--font-size-sm);
  transition: color var(--transition-base);
  position: relative;
}

.footer-link::after {
  content: '';
  position: absolute;
  bottom: -2px;
  left: 0;
  width: 0;
  height: 1px;
  background: var(--color-accent-primary);
  transition: width var(--transition-base);
}

.footer-link:hover {
  color: var(--color-accent-primary);
}

.footer-link:hover::after {
  width: 100%;
}

.footer-bottom {
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: var(--spacing-sm);
}

.footer-text {
  color: var(--color-text-muted);
  font-size: var(--font-size-xs);
}

.footer-tech {
  color: var(--color-text-muted);
  font-size: var(--font-size-xs);
  font-family: var(--font-family-mono);
}

/* ============================================
   Page Transitions
   ============================================ */
.page-enter-active,
.page-leave-active {
  transition: opacity var(--transition-slow), transform var(--transition-slow);
}

.page-enter-from {
  opacity: 0;
  transform: translateY(30px);
}

.page-leave-to {
  opacity: 0;
  transform: translateY(-30px);
}

/* ============================================
   Custom Element Plus Styles
   ============================================ */
:deep(.user-dropdown) {
  padding: 0;
  background: var(--color-bg-tertiary);
  border: 1px solid var(--color-border);
  border-radius: var(--radius-lg);
  overflow: hidden;
  box-shadow: var(--shadow-lg);
  min-width: 280px;
}

.dropdown-header {
  padding: var(--spacing-xl);
  background: var(--color-accent-gradient);
  display: flex;
  align-items: center;
  gap: var(--spacing-lg);
  margin-bottom: var(--spacing-md);
}

.dropdown-user-info {
  display: flex;
  flex-direction: column;
  line-height: 1.2;
}

.dropdown-username {
  font-size: var(--font-size-lg);
  font-weight: var(--font-weight-semibold);
  color: white;
}

.dropdown-email {
  font-size: var(--font-size-sm);
  color: rgba(255, 255, 255, 0.8);
  margin-top: var(--spacing-xs);
}

.dropdown-role {
  font-size: var(--font-size-xs);
  color: rgba(255, 255, 255, 0.7);
  margin-top: var(--spacing-xs);
  display: inline-block;
  padding: 2px 8px;
  background: rgba(255, 255, 255, 0.2);
  border-radius: var(--radius-full);
}

:deep(.user-dropdown .el-dropdown-menu__item) {
  padding: var(--spacing-md) var(--spacing-xl);
  display: flex;
  align-items: center;
  gap: var(--spacing-md);
  color: var(--color-text-secondary);
  transition: all var(--transition-base);
}

:deep(.user-dropdown .el-dropdown-menu__item:hover) {
  background: var(--color-bg-primary);
  color: var(--color-text-primary);
}

:deep(.el-dropdown-menu__item .el-icon) {
  font-size: var(--font-size-base);
  color: var(--color-accent-primary);
}

/* ============================================
   Responsive Design
   ============================================ */
@media (max-width: 768px) {
  .menu-toggle {
    display: flex;
    align-items: center;
    justify-content: center;
  }

  .desktop-nav {
    display: none;
  }

  .footer-links {
    gap: var(--spacing-lg);
  }
}

@media (max-width: 480px) {
  .header-container {
    padding: 0 var(--spacing-md);
  }

  .main-content {
    padding: var(--spacing-lg) var(--spacing-md);
  }

  .logo-subtitle {
    display: none;
  }

  .footer-links {
    gap: var(--spacing-md);
  }

  .footer-title {
    font-size: var(--font-size-xl);
  }
}
</style>
