<template>
  <div class="alerts-page page-container">
    <div class="page-header">
      <h1 class="page-title">告警中心</h1>
      <el-button :loading="loading" @click="load">刷新</el-button>
    </div>

    <el-tabs v-model="activeTab" class="alerts-tabs">
      <el-tab-pane label="告警记录" name="list">
        <div class="content-card">
          <div class="filter-row">
            <span class="filter-label">等级：</span>
            <el-select v-model="filterLevel" placeholder="全部" clearable style="width: 100px" @change="load">
              <el-option label="全部" value="" />
              <el-option label="警告" value="warning" />
              <el-option label="严重" value="critical" />
            </el-select>
            <span class="filter-label">时间：</span>
            <el-date-picker
              v-model="filterTimeRange"
              type="datetimerange"
              range-separator="至"
              start-placeholder="开始"
              end-placeholder="结束"
              format="MM-DD HH:mm"
              value-format="YYYY-MM-DDTHH:mm:ss.SSSZ"
              style="width: 320px"
              clearable
              @change="load"
            />
            <el-button type="primary" @click="load">查询</el-button>
          </div>
          <el-table v-loading="loading" :data="alertList" stripe>
            <el-table-column prop="id" label="ID" width="70" />
            <el-table-column label="等级" width="90">
              <template #default="{ row }">
                <el-tag :type="row.alert_level === 'critical' ? 'danger' : 'warning'" size="small">
                  {{ row.alert_level === 'critical' ? '严重' : '警告' }}
                </el-tag>
              </template>
            </el-table-column>
            <el-table-column prop="alert_type" label="类型" width="90">
              <template #default="{ row }">{{ typeLabel(row.alert_type) }}</template>
            </el-table-column>
            <el-table-column prop="message" label="消息" min-width="180" />
            <el-table-column prop="hostname" label="节点" width="120" />
            <el-table-column prop="ip" label="IP" width="130" />
            <el-table-column label="时间" width="110">
              <template #default="{ row }">{{ formatAlertTime(row.create_time) }}</template>
            </el-table-column>
          </el-table>
        </div>
      </el-tab-pane>

      <el-tab-pane label="告警规则" name="rules">
        <div class="content-card">
          <div class="toolbar">
            <el-button type="primary" @click="openRuleForm()">添加规则</el-button>
          </div>
          <el-table v-loading="ruleLoading" :data="ruleList" stripe>
            <el-table-column prop="name" label="规则名称" min-width="140" />
            <el-table-column prop="metric_type" label="指标类型" width="100">
              <template #default="{ row }">{{ typeLabel(row.metric_type) }}</template>
            </el-table-column>
            <el-table-column label="条件" width="140">
              <template #default="{ row }">{{ row.operator === 'gt' ? '大于' : '小于' }} {{ row.threshold }}%</template>
            </el-table-column>
            <el-table-column label="等级" width="90">
              <template #default="{ row }">
                <el-tag :type="row.alert_level === 'critical' ? 'danger' : 'warning'" size="small">
                  {{ row.alert_level === 'critical' ? '严重' : '警告' }}
                </el-tag>
              </template>
            </el-table-column>
            <el-table-column prop="message_tpl" label="告警文案" min-width="140" show-overflow-tooltip />
            <el-table-column label="启用" width="80">
              <template #default="{ row }">
                <el-switch v-model="row.enabled" @change="toggleRule(row)" />
              </template>
            </el-table-column>
            <el-table-column label="操作" width="120" fixed="right">
              <template #default="{ row }">
                <el-button type="primary" link size="small" @click="openRuleForm(row)">编辑</el-button>
                <el-button type="danger" link size="small" @click="deleteRule(row)">删除</el-button>
              </template>
            </el-table-column>
          </el-table>
        </div>
      </el-tab-pane>

      <el-tab-pane label="告警通知" name="webhooks">
        <div class="content-card">
          <div class="toolbar">
            <el-button type="primary" @click="openWebhookForm()">添加 Webhook</el-button>
          </div>
          <el-table v-loading="webhookLoading" :data="webhookList" stripe>
            <el-table-column prop="name" label="名称" width="140" />
            <el-table-column prop="url" label="Webhook URL" min-width="260" show-overflow-tooltip />
            <el-table-column label="启用" width="80">
              <template #default="{ row }">
                <el-switch v-model="row.enabled" @change="toggleWebhook(row)" />
              </template>
            </el-table-column>
            <el-table-column label="操作" width="120" fixed="right">
              <template #default="{ row }">
                <el-button type="primary" link size="small" @click="openWebhookForm(row)">编辑</el-button>
                <el-button type="danger" link size="small" @click="deleteWebhook(row)">删除</el-button>
              </template>
            </el-table-column>
          </el-table>
        </div>
      </el-tab-pane>
    </el-tabs>

    <el-dialog v-model="ruleDialogVisible" :title="editingRule ? '编辑规则' : '添加规则'" width="480" @close="editingRule = null">
      <el-form :model="ruleForm" label-width="100px">
        <el-form-item label="规则名称" required>
          <el-input v-model="ruleForm.name" placeholder="如：CPU 使用率超 90%" />
        </el-form-item>
        <el-form-item label="指标类型" required>
          <el-select v-model="ruleForm.metric_type" placeholder="选择指标" style="width: 100%">
            <el-option label="CPU" value="cpu" />
            <el-option label="内存" value="memory" />
            <el-option label="磁盘" value="disk" />
          </el-select>
        </el-form-item>
        <el-form-item label="条件" required>
          <div class="condition-row">
            <el-select v-model="ruleForm.operator" style="width: 100px" placeholder="大于/小于">
              <el-option label="大于" value="gt" />
              <el-option label="小于" value="lt" />
            </el-select>
            <el-input
              v-model.number="ruleForm.threshold"
              type="number"
              placeholder="阈值 0-100"
              min="0"
              max="100"
              step="0.1"
              style="width: 120px; margin-left: 12px"
            />
            <span class="unit">%</span>
          </div>
        </el-form-item>
        <el-form-item label="告警等级">
          <el-select v-model="ruleForm.alert_level" style="width: 100%">
            <el-option label="警告" value="warning" />
            <el-option label="严重" value="critical" />
          </el-select>
        </el-form-item>
        <el-form-item label="告警文案">
          <el-input v-model="ruleForm.message_tpl" placeholder="可选，为空则用规则名称" type="textarea" :rows="2" />
        </el-form-item>
        <el-form-item label="启用">
          <el-switch v-model="ruleForm.enabled" />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="ruleDialogVisible = false">取消</el-button>
        <el-button type="primary" :loading="ruleSubmitting" @click="submitRule">确定</el-button>
      </template>
    </el-dialog>

    <el-dialog v-model="webhookDialogVisible" title="Webhook 通知" width="560" @close="editingWebhook = null">
      <el-form :model="webhookForm" label-width="100px">
        <el-form-item label="名称" required>
          <el-input v-model="webhookForm.name" placeholder="如：钉钉/企业微信" />
        </el-form-item>
        <el-form-item label="Webhook URL" required>
          <el-input v-model="webhookForm.url" placeholder="https://..." type="textarea" :rows="2" />
        </el-form-item>
        <el-form-item label="告警模板">
          <el-input
            v-model="webhookForm.template"
            type="textarea"
            :rows="4"
            placeholder="留空则使用默认 JSON。可用变量：{{.AlertLevel}} {{.AlertType}} {{.Message}} {{.NodeID}} {{.NodeInfo}} {{.CreateTime}}"
          />
          <div class="template-preset">
            <el-button link type="primary" @click="webhookForm.template = defaultWebhookTemplate">使用默认模板</el-button>
          </div>
        </el-form-item>
        <el-form-item label="启用">
          <el-switch v-model="webhookForm.enabled" />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="webhookDialogVisible = false">取消</el-button>
        <el-button type="primary" :loading="webhookSubmitting" @click="submitWebhook">确定</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup>
import { ref, onMounted, watch } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import { alertApi, webhookApi } from '../api'

const defaultWebhookTemplate = '{"msg_type":"text","content":{"text":"【{{.AlertLevel}}】{{.Message}}\n节点: {{.NodeInfo}}\n时间: {{.CreateTime}}"}}'

const activeTab = ref('list')
const loading = ref(false)
const alertList = ref([])
const filterLevel = ref('')
const filterTimeRange = ref(null)
const ruleLoading = ref(false)
const ruleList = ref([])
const ruleDialogVisible = ref(false)
const ruleSubmitting = ref(false)
const editingRule = ref(null)
const webhookLoading = ref(false)
const webhookList = ref([])
const webhookDialogVisible = ref(false)
const webhookSubmitting = ref(false)
const editingWebhook = ref(null)
const webhookForm = ref({ name: '', url: '', template: '', enabled: true })
const ruleForm = ref({
  name: '',
  metric_type: 'cpu',
  operator: 'gt',
  threshold: 85,
  alert_level: 'warning',
  message_tpl: '',
  enabled: true,
})

function typeLabel(type) {
  const m = { cpu: 'CPU', memory: '内存', disk: '磁盘', offline: '离线' }
  return m[type] || type
}

function formatAlertTime(t) {
  if (!t) return '-'
  const d = new Date(t)
  const m = String(d.getMonth() + 1).padStart(2, '0')
  const day = String(d.getDate()).padStart(2, '0')
  const h = String(d.getHours()).padStart(2, '0')
  const min = String(d.getMinutes()).padStart(2, '0')
  return `${m}-${day} ${h}:${min}`
}

function load() {
  loading.value = true
  const params = {}
  if (filterLevel.value) params.level = filterLevel.value
  if (Array.isArray(filterTimeRange.value) && filterTimeRange.value.length === 2) {
    params.start_time = filterTimeRange.value[0]
    params.end_time = filterTimeRange.value[1]
  }
  alertApi.list(100, params).then((res) => {
    if (res.data.code === 0) alertList.value = res.data.data || []
  }).finally(() => { loading.value = false })
}

function loadRules() {
  ruleLoading.value = true
  alertApi.ruleList().then((res) => {
    if (res.data.code === 0) ruleList.value = res.data.data || []
  }).finally(() => { ruleLoading.value = false })
}

watch(activeTab, (tab) => {
  if (tab === 'rules') loadRules()
  if (tab === 'webhooks') loadWebhooks()
})

function openRuleForm(row) {
  editingRule.value = row ? { ...row } : null
  if (row) {
    ruleForm.value = {
      name: row.name,
      metric_type: row.metric_type,
      operator: row.operator,
      threshold: row.threshold,
      alert_level: row.alert_level,
      message_tpl: row.message_tpl || '',
      enabled: row.enabled,
    }
  } else {
    ruleForm.value = {
      name: '',
      metric_type: 'cpu',
      operator: 'gt',
      threshold: 85,
      alert_level: 'warning',
      message_tpl: '',
      enabled: true,
    }
  }
  ruleDialogVisible.value = true
}

function submitRule() {
  const { name, metric_type, operator, alert_level, message_tpl, enabled } = ruleForm.value
  if (!name?.trim()) {
    ElMessage.warning('请输入规则名称')
    return
  }
  let threshold = Number(ruleForm.value.threshold)
  if (!Number.isFinite(threshold) || threshold < 0 || threshold > 100) {
    ElMessage.warning('请输入 0-100 之间的阈值')
    return
  }
  ruleSubmitting.value = true
  const body = { name: name.trim(), metric_type, operator, threshold, alert_level, message_tpl: message_tpl?.trim() || '', enabled }
  const p = editingRule.value
    ? alertApi.ruleUpdate(editingRule.value.id, body)
    : alertApi.ruleAdd(body)
  p.then((res) => {
    if (res.data.code === 0) {
      ElMessage.success(editingRule.value ? '已更新' : '已添加')
      ruleDialogVisible.value = false
      loadRules()
    } else {
      ElMessage.error(res.data.msg || '操作失败')
    }
  }).finally(() => { ruleSubmitting.value = false })
}

function toggleRule(row) {
  alertApi.ruleUpdate(row.id, { enabled: row.enabled }).then((res) => {
    if (res.data.code === 0) ElMessage.success('已更新')
    else row.enabled = !row.enabled
  }).catch(() => { row.enabled = !row.enabled })
}

function deleteRule(row) {
  ElMessageBox.confirm(`确定删除规则「${row.name}」？`, '提示', { type: 'warning' }).then(() => {
    alertApi.ruleDelete(row.id).then((res) => {
      if (res.data.code === 0) {
        ElMessage.success('已删除')
        loadRules()
      } else {
        ElMessage.error(res.data.msg || '删除失败')
      }
    })
  }).catch(() => {})
}

function loadWebhooks() {
  webhookLoading.value = true
  webhookApi.list().then((res) => {
    if (res.data.code === 0) webhookList.value = res.data.data || []
  }).finally(() => { webhookLoading.value = false })
}

function openWebhookForm(row) {
  editingWebhook.value = row ? { ...row } : null
  if (row) {
    webhookForm.value = { name: row.name, url: row.url, template: row.template || '', enabled: row.enabled }
  } else {
    webhookForm.value = { name: '', url: '', template: '', enabled: true }
  }
  webhookDialogVisible.value = true
}

function submitWebhook() {
  const { name, url, template, enabled } = webhookForm.value
  if (!name?.trim()) {
    ElMessage.warning('请输入名称')
    return
  }
  if (!url?.trim()) {
    ElMessage.warning('请输入 Webhook URL')
    return
  }
  webhookSubmitting.value = true
  const body = { name: name.trim(), url: url.trim(), template: (template || '').trim(), enabled }
  const p = editingWebhook.value
    ? webhookApi.update(editingWebhook.value.id, body)
    : webhookApi.add(body)
  p.then((res) => {
    if (res.data.code === 0) {
      ElMessage.success(editingWebhook.value ? '已更新' : '已添加')
      webhookDialogVisible.value = false
      loadWebhooks()
    } else {
      ElMessage.error(res.data.msg || '操作失败')
    }
  }).finally(() => { webhookSubmitting.value = false })
}

function toggleWebhook(row) {
  webhookApi.update(row.id, { enabled: row.enabled }).then((res) => {
    if (res.data.code === 0) ElMessage.success('已更新')
    else row.enabled = !row.enabled
  }).catch(() => { row.enabled = !row.enabled })
}

function deleteWebhook(row) {
  ElMessageBox.confirm(`确定删除「${row.name}」？`, '提示', { type: 'warning' }).then(() => {
    webhookApi.delete(row.id).then((res) => {
      if (res.data.code === 0) {
        ElMessage.success('已删除')
        loadWebhooks()
      } else {
        ElMessage.error(res.data.msg || '删除失败')
      }
    })
  }).catch(() => {})
}

onMounted(() => {
  load()
})
</script>

<style scoped>
.alerts-page { max-width: 1440px; }
.page-header { margin-bottom: var(--space-lg); }
.page-title { font-size: 20px; font-weight: 600; color: var(--color-text); }
.alerts-tabs { margin-top: var(--space-sm); }
.alerts-tabs :deep(.el-tabs__header) { margin-bottom: var(--space-md); }
.alerts-tabs :deep(.el-tabs__item) { font-size: 14px; }
.alerts-tabs :deep(.el-tabs__nav-wrap::after) { display: none; }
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
.alerts-tabs :deep(.el-tabs__item.is-active) { color: var(--color-primary); font-weight: 500; }
.alerts-tabs :deep(.el-tabs__indicator) { background: var(--color-primary); }
.alerts-tabs :deep(.el-tabs__active-bar) { background: var(--color-primary); }
.toolbar { margin-bottom: var(--space-md); }
.filter-row { display: flex; align-items: center; flex-wrap: wrap; gap: var(--space-md); margin-bottom: var(--space-md); }
.filter-row .filter-label { font-size: 14px; color: var(--color-text-tertiary); }
.condition-row { display: flex; align-items: center; }
.condition-row .unit { margin-left: var(--space-sm); color: var(--color-text-tertiary); font-size: 14px; }
.template-preset { margin-top: var(--space-xs); font-size: 12px; color: var(--color-text-tertiary); }
</style>
