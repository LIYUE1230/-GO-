<template>
  <div class="nodes-page page-container">
    <div class="page-header">
      <h1 class="page-title">节点管理</h1>
      <el-button type="primary" @click="showAdd">添加节点</el-button>
    </div>

    <div class="content-card">
      <el-table v-loading="loading" :data="nodeList" stripe>
        <el-table-column type="expand">
          <template #default="{ row }">
            <div v-if="nodeInfoMap[row.id]" class="node-info-panel">
              <div v-if="nodeInfoMap[row.id].loading" class="info-loading">正在获取主机信息...</div>
              <div v-else-if="nodeInfoMap[row.id].error" class="info-error">{{ nodeInfoMap[row.id].error }}</div>
              <div v-else class="info-grid">
                <div class="info-item"><span class="info-label">操作系统</span><span>{{ nodeInfoMap[row.id].data?.os || '-' }}</span></div>
                <div class="info-item"><span class="info-label">内核</span><span class="info-kernel">{{ nodeInfoMap[row.id].data?.kernel || '-' }}</span></div>
                <div class="info-item"><span class="info-label">CPU 核数</span><span>{{ nodeInfoMap[row.id].data?.cpu_cores ?? '-' }}</span></div>
                <div class="info-item"><span class="info-label">总内存</span><span>{{ nodeInfoMap[row.id].data?.mem_total_mb != null ? nodeInfoMap[row.id].data.mem_total_mb + ' MB' : '-' }}</span></div>
                <div class="info-item"><span class="info-label">运行时长</span><span>{{ nodeInfoMap[row.id].data?.uptime || '-' }}</span></div>
              </div>
            </div>
            <div v-else class="node-info-panel">
              <el-button type="primary" link @click="fetchNodeInfo(row)">获取主机信息</el-button>
            </div>
          </template>
        </el-table-column>
        <el-table-column prop="hostname" label="主机名" min-width="120" />
        <el-table-column prop="ip" label="IP" width="140" />
        <el-table-column label="状态" width="90">
          <template #default="{ row }">
            <el-tag :type="row.status === 'online' ? 'success' : 'info'" size="small">
              {{ row.status === 'online' ? '在线' : '离线' }}
            </el-tag>
          </template>
        </el-table-column>
        <el-table-column label="CPU" width="80">
          <template #default="{ row }">{{ metricMap[row.id]?.cpu_usage != null ? metricMap[row.id].cpu_usage.toFixed(1) + '%' : '-' }}</template>
        </el-table-column>
        <el-table-column label="内存" width="80">
          <template #default="{ row }">{{ metricMap[row.id]?.memory_usage != null ? metricMap[row.id].memory_usage.toFixed(1) + '%' : '-' }}</template>
        </el-table-column>
        <el-table-column label="磁盘" width="80">
          <template #default="{ row }">{{ metricMap[row.id]?.disk_usage != null ? metricMap[row.id].disk_usage.toFixed(1) + '%' : '-' }}</template>
        </el-table-column>
        <el-table-column label="操作" width="140" fixed="right">
          <template #default="{ row }">
            <el-button type="primary" link size="small" @click="fetchNodeInfo(row)">主机信息</el-button>
            <el-button type="danger" link size="small" @click="removeNode(row)">删除</el-button>
          </template>
        </el-table-column>
      </el-table>
    </div>

    <el-dialog v-model="addVisible" title="添加节点" width="420" @close="addForm = {}">
      <el-form :model="addForm" label-width="80px">
        <el-form-item label="主机名" required>
          <el-input v-model="addForm.hostname" placeholder="如 node-1" />
        </el-form-item>
        <el-form-item label="IP" required>
          <el-input v-model="addForm.ip" placeholder="192.168.1.100" />
        </el-form-item>
        <el-form-item label="SSH 端口">
          <el-input-number v-model="addForm.ssh_port" :min="1" :max="65535" style="width: 100%" />
        </el-form-item>
        <el-form-item label="用户名" required>
          <el-input v-model="addForm.username" placeholder="root" />
        </el-form-item>
        <el-form-item label="密码" required>
          <el-input v-model="addForm.password" type="password" placeholder="SSH 登录密码" show-password />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="addVisible = false">取消</el-button>
        <el-button type="primary" :loading="addSubmitting" @click="submitAdd">确定</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup>
import { ref, computed, onMounted, onUnmounted } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import { nodeApi, metricApi } from '../api'

const loading = ref(false)
const nodeList = ref([])
const metrics = ref([])
const nodeInfoMap = ref({})
const addVisible = ref(false)
const addSubmitting = ref(false)
const addForm = ref({
  hostname: '',
  ip: '',
  ssh_port: 22,
  username: '',
  password: '',
})

const metricMap = computed(() => {
  const m = {}
  for (const x of metrics.value) m[x.node_id] = x
  return m
})

function load() {
  loading.value = true
  Promise.all([nodeApi.list(), metricApi.dashboard()])
    .then(([r1, r2]) => {
      if (r1.data.code === 0) nodeList.value = r1.data.data || []
      if (r2.data.code === 0 && r2.data.data?.metrics) metrics.value = r2.data.data.metrics
    })
    .finally(() => { loading.value = false })
}

function fetchNodeInfo(row) {
  nodeInfoMap.value[row.id] = { loading: true }
  nodeApi.probe(row.id).then((res) => {
    if (res.data.code === 0) {
      nodeInfoMap.value[row.id] = { data: res.data.data }
    } else {
      nodeInfoMap.value[row.id] = { error: res.data.msg || '获取失败' }
    }
  }).catch((e) => {
    nodeInfoMap.value[row.id] = { error: e.response?.data?.msg || e.message || '请求失败' }
  }).finally(() => {
    if (nodeInfoMap.value[row.id]) nodeInfoMap.value[row.id].loading = false
  })
}

function showAdd() {
  addForm.value = { hostname: '', ip: '', ssh_port: 22, username: '', password: '' }
  addVisible.value = true
}

function submitAdd() {
  const { hostname, ip, ssh_port, username, password } = addForm.value
  if (!hostname?.trim() || !ip?.trim() || !username?.trim() || !password) {
    ElMessage.warning('请填写主机名、IP、用户名和密码')
    return
  }
  addSubmitting.value = true
  nodeApi.add({ hostname: hostname.trim(), ip: ip.trim(), ssh_port: ssh_port || 22, username: username.trim(), password })
    .then((res) => {
      if (res.data.code === 0) {
        ElMessage.success('添加成功')
        addVisible.value = false
        load()
      } else {
        ElMessage.error(res.data.msg || '添加失败')
      }
    })
    .finally(() => { addSubmitting.value = false })
}

function removeNode(row) {
  ElMessageBox.confirm(`确定删除节点「${row.hostname}」？`, '提示', {
    type: 'warning',
  }).then(() => {
    nodeApi.remove(row.id).then((res) => {
      if (res.data.code === 0) {
        ElMessage.success('已删除')
        load()
      } else {
        ElMessage.error(res.data.msg || '删除失败')
      }
    })
  }).catch(() => {})
}

let refreshTimer
onMounted(() => {
  load()
  refreshTimer = setInterval(load, 5000)
})
onUnmounted(() => {
  if (refreshTimer) clearInterval(refreshTimer)
})
</script>

<style scoped>
.nodes-page { max-width: 1440px; }
.page-header { margin-bottom: var(--space-lg); }
.page-title { font-size: 20px; font-weight: 600; color: var(--color-text); }
.content-card {
  background: var(--color-bg-elevated);
  border-radius: var(--radius-lg);
  padding: var(--space-lg);
  border: 1px solid var(--color-border-light);
  box-shadow: var(--shadow-md);
  transition: box-shadow 0.2s;
}
.content-card:hover {
  box-shadow: 0 10px 28px rgba(121, 40, 202, 0.08);
}
.node-info-panel {
  padding: var(--space-md) var(--space-lg);
  background: var(--color-bg);
  border-radius: var(--radius-md);
}
.info-loading, .info-error { color: var(--color-text-tertiary); font-size: 13px; }
.info-error { color: var(--color-danger); }
.info-grid { display: grid; grid-template-columns: repeat(auto-fill, minmax(200px, 1fr)); gap: var(--space-md) var(--space-lg); }
.info-item { font-size: 13px; }
.info-label { color: var(--color-text-tertiary); margin-right: var(--space-sm); }
.info-kernel { font-family: ui-monospace, monospace; font-size: 12px; word-break: break-all; }
</style>
