import axios from 'axios'
import router from '../router'

const baseURL = import.meta.env.DEV ? '' : ''
const client = axios.create({ baseURL, timeout: 10000 })

client.interceptors.request.use((config) => {
  const token = localStorage.getItem('token')
  if (token) config.headers.Authorization = `Bearer ${token}`
  return config
})

client.interceptors.response.use(
  (res) => res,
  (err) => {
    if (err.response?.status === 401) {
      localStorage.removeItem('token')
      if (router.currentRoute.value.path !== '/login') {
        router.replace('/login')
      }
    }
    return Promise.reject(err)
  }
)

export const authApi = {
  login: (username, password) => client.post('/api/auth/login', { username, password }),
}

export const nodeApi = {
  list: () => client.get('/api/node/list'),
  get: (id) => client.get(`/api/node/${id}`),
  probe: (id) => client.get(`/api/node/${id}/probe`),
  exec: (id, body) => client.post(`/api/node/${id}/exec`, body, { timeout: 60000 }),
  add: (body) => client.post('/api/node/add', body),
  remove: (id) => client.delete(`/api/node/${id}`),
}

export const metricApi = {
  dashboard: () => client.get('/api/metric/dashboard'),
  latest: (nodeId) => client.get('/api/metric/latest', { params: nodeId ? { node_id: nodeId } : {} }),
  history: (nodeId, opts = {}) => {
    const params = {}
    if (opts.limit != null) params.limit = opts.limit
    if (opts.start_time) params.start_time = opts.start_time
    if (opts.end_time) params.end_time = opts.end_time
    return client.get(`/api/metric/history/${nodeId}`, { params })
  },
}

export const alertApi = {
  list: (limit = 100, params = {}) => client.get('/api/alert/list', { params: { limit, ...params } }),
  stats: () => client.get('/api/alert/stats'),
  ruleList: () => client.get('/api/alert/rule/list'),
  ruleAdd: (body) => client.post('/api/alert/rule/add', body),
  ruleUpdate: (id, body) => client.put(`/api/alert/rule/${id}`, body),
  ruleDelete: (id) => client.delete(`/api/alert/rule/${id}`),
}
export const webhookApi = {
  list: () => client.get('/api/webhook/list'),
  add: (body) => client.post('/api/webhook/add', body),
  update: (id, body) => client.put(`/api/webhook/${id}`, body),
  delete: (id) => client.delete(`/api/webhook/${id}`),
}

export function wsAlertUrl() {
  const base = import.meta.env.DEV ? 'ws://127.0.0.1:5173' : (window.location.origin || '')
  const path = base.replace(/^http/, 'ws') + (import.meta.env.DEV ? '' : '') + '/ws/alert'
  if (import.meta.env.DEV) return 'ws://127.0.0.1:8080/ws/alert'
  const u = new URL(window.location.href)
  u.protocol = u.protocol === 'https:' ? 'wss:' : 'ws:'
  u.pathname = '/ws/alert'
  return u.toString()
}
