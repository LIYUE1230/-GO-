import { createRouter, createWebHistory } from 'vue-router'

const routes = [
  { path: '/login', name: 'Login', component: () => import('../views/Login.vue'), meta: { title: '登录', auth: false } },
  { path: '/', name: 'Dashboard', component: () => import('../views/Dashboard.vue'), meta: { title: '仪表盘', auth: true } },
  { path: '/nodes', name: 'Nodes', component: () => import('../views/Nodes.vue'), meta: { title: '节点管理', auth: true } },
  { path: '/remote-exec', name: 'RemoteExec', component: () => import('../views/RemoteExec.vue'), meta: { title: '远程执行', auth: true } },
  { path: '/alerts', name: 'Alerts', component: () => import('../views/Alerts.vue'), meta: { title: '告警中心', auth: true } },
]

const router = createRouter({
  history: createWebHistory(),
  routes,
})

router.beforeEach((to, from, next) => {
  const token = localStorage.getItem('token')
  if (to.meta.auth === false) {
    if (token && to.path === '/login') {
      next('/')
    } else {
      next()
    }
    return
  }
  if (!token) {
    next('/login')
    return
  }
  next()
})

router.afterEach((to) => {
  document.title = to.meta.title ? `${to.meta.title} - 云资源监控` : '云资源监控'
})

export default router
