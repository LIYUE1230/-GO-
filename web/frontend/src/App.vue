<template>
  <el-config-provider :locale="zhCn">
    <router-view v-if="isLoginPage" />
    <div v-else class="app-layout">
      <aside class="sidebar">
        <div class="logo">
          <span class="logo-text">云资源监控</span>
        </div>
        <nav class="nav-menu">
          <router-link to="/" class="nav-item" :class="{ active: route.path === '/' }">
            <span class="nav-icon" v-html="iconDashboard"></span>
            <span class="nav-label">仪表盘</span>
          </router-link>
          <router-link to="/nodes" class="nav-item" :class="{ active: route.path === '/nodes' }">
            <span class="nav-icon" v-html="iconNodes"></span>
            <span class="nav-label">节点管理</span>
          </router-link>
          <router-link to="/remote-exec" class="nav-item" :class="{ active: route.path === '/remote-exec' }">
            <span class="nav-icon" v-html="iconExec"></span>
            <span class="nav-label">远程执行</span>
          </router-link>
          <router-link to="/alerts" class="nav-item" :class="{ active: route.path === '/alerts' }">
            <span class="nav-icon" v-html="iconAlerts"></span>
            <span class="nav-label">告警中心</span>
          </router-link>
        </nav>
      </aside>
      <div class="main-area">
        <header class="header">
          <div class="header-left">
            <span class="breadcrumb">Pages / {{ route.meta.title || 'Dashboard' }}</span>
            <h1 class="page-heading">{{ route.meta.title || '首页' }}</h1>
          </div>
          <div class="header-right">
            <div class="search-wrap">
              <span class="search-icon">⌕</span>
              <span class="search-placeholder">搜索</span>
            </div>
            <span class="user-tip">admin</span>
            <el-button type="primary" link size="small" class="btn-logout" @click="logout">退出登录</el-button>
          </div>
        </header>
        <main class="content">
          <router-view v-slot="{ Component }">
            <keep-alive>
              <component :is="Component" />
            </keep-alive>
          </router-view>
        </main>
      </div>
    </div>
  </el-config-provider>
</template>

<script setup>
import { computed } from 'vue'
import zhCn from 'element-plus/dist/locale/zh-cn.mjs'
import { useRoute, useRouter } from 'vue-router'
import { useAlertWs } from './composables/useAlertWs'

const route = useRoute()
const router = useRouter()
const isLoginPage = computed(() => route.path === '/login')

const iconDashboard = '<svg viewBox="0 0 24 24" fill="currentColor" width="18" height="18"><path d="M3 13h8V3H3v10zm0 8h8v-6H3v6zm10 0h8V11h-8v10zm0-18v6h8V3h-8z"/></svg>'
const iconNodes = '<svg viewBox="0 0 24 24" fill="currentColor" width="18" height="18"><path d="M12 2C6.48 2 2 6.48 2 12s4.48 10 10 10 10-4.48 10-10S17.52 2 12 2zm-1 17.93c-3.95-.49-7-3.85-7-7.93 0-.62.08-1.21.21-1.79L9 15v1c0 1.1.9 2 2 2v1.93zm6.9-2.54c-.26-.81-1-1.39-1.9-1.39h-1v-3c0-.55-.45-1-1-1H8v-2h2c.55 0 1-.45 1-1V7h2c1.1 0 2-.9 2-2v-.41c2.93 1.19 5 4.06 5 7.41 0 2.08-.8 3.97-2.1 5.39z"/></svg>'
const iconExec = '<svg viewBox="0 0 24 24" fill="currentColor" width="18" height="18"><path d="M8 5v14l11-7z"/></svg>'
const iconAlerts = '<svg viewBox="0 0 24 24" fill="currentColor" width="18" height="18"><path d="M12 22c1.1 0 2-.9 2-2h-4c0 1.1.89 2 2 2zm6-6v-5c0-3.07-1.64-5.64-4.5-6.32V4c0-.83-.67-1.5-1.5-1.5s-1.5.67-1.5 1.5v.68C7.63 5.36 6 7.92 6 11v5l-2 2v1h16v-1l-2-2z"/></svg>'

function logout() {
  localStorage.removeItem('token')
  router.push('/login')
}

useAlertWs()
</script>

<style scoped>
.app-layout {
  display: flex;
  height: 100vh;
  background: var(--color-bg);
}

.sidebar {
  width: var(--sidebar-width);
  background: var(--sidebar-bg);
  flex-shrink: 0;
  box-shadow: 4px 0 24px rgba(121, 40, 202, 0.06);
}

.logo {
  height: 80px;
  display: flex;
  align-items: center;
  padding: 0 24px;
  border-bottom: 1px solid var(--color-border-light);
}

.logo-text {
  font-size: 16px;
  font-weight: 700;
  color: var(--color-primary);
  letter-spacing: -0.02em;
}

.nav-menu {
  padding: 16px 12px;
}

.nav-item {
  display: flex;
  align-items: center;
  gap: 12px;
  padding: 12px 16px;
  margin-bottom: 4px;
  border-radius: var(--radius-lg);
  color: var(--sidebar-text);
  text-decoration: none;
  font-size: 14px;
  font-weight: 500;
  transition: all 0.2s;
}

.nav-item .nav-icon {
  display: flex;
  align-items: center;
  justify-content: center;
  color: inherit;
}

.nav-item:hover {
  color: var(--color-primary);
  background: var(--sidebar-hover);
}

.nav-item.active {
  color: var(--color-primary);
  background: var(--color-primary-light);
}

.nav-label {
  font-size: 14px;
}

.main-area {
  flex: 1;
  display: flex;
  flex-direction: column;
  min-width: 0;
}

.header {
  min-height: var(--header-height);
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 16px 28px;
  background: var(--color-bg-elevated);
  border-bottom: 1px solid var(--color-border-light);
  box-shadow: var(--shadow-sm);
}

.header-left {
  display: flex;
  flex-direction: column;
  gap: 2px;
}

.breadcrumb {
  font-size: 12px;
  color: var(--color-text-tertiary);
}

.page-heading {
  font-size: 20px;
  font-weight: 700;
  color: var(--color-text);
  letter-spacing: -0.02em;
}

.header-right {
  display: flex;
  align-items: center;
  gap: 20px;
}

.search-wrap {
  display: flex;
  align-items: center;
  gap: 8px;
  padding: 8px 14px;
  background: var(--color-bg);
  border-radius: var(--radius-lg);
  min-width: 160px;
  border: 1px solid var(--color-border-light);
}

.search-icon {
  font-size: 14px;
  color: var(--color-text-tertiary);
}

.search-placeholder {
  font-size: 13px;
  color: var(--color-text-placeholder);
}

.user-tip {
  font-size: 13px;
  color: var(--color-text-secondary);
}

.btn-logout {
  color: var(--color-primary) !important;
}

.content {
  flex: 1;
  overflow: auto;
  padding: var(--space-lg);
  position: relative;
  background: var(--color-bg);
}

.content::before {
  content: '';
  position: absolute;
  inset: 0;
  background-image: radial-gradient(circle at 1px 1px, rgba(121, 40, 202, 0.03) 1px, transparent 0);
  background-size: 24px 24px;
  pointer-events: none;
}
</style>
