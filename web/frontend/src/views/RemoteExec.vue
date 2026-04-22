<template>
  <div class="remote-exec-page page-container">
    <div class="page-header">
      <h1 class="page-title">远程执行</h1>
    </div>

    <div class="content-card">
      <div class="exec-form">
        <el-form label-width="100px" label-position="top">
          <el-form-item label="选择节点">
            <el-select
              v-model="nodeId"
              placeholder="选择要执行脚本的节点"
              style="width: 100%"
              filterable
            >
              <el-option
                v-for="n in nodeList"
                :key="n.id"
                :label="`${n.hostname} (${n.ip})`"
                :value="n.id"
              />
            </el-select>
          </el-form-item>
          <el-form-item label="工作目录（可选）">
            <el-input
              v-model="workDir"
              placeholder="如 /tmp 或留空使用节点当前默认目录"
              clearable
            />
          </el-form-item>
          <el-form-item label="脚本内容">
            <el-input
              v-model="script"
              type="textarea"
              :rows="12"
              placeholder="输入要远程执行的 bash 脚本，例如：&#10;echo hello&#10;ls -la&#10;df -h"
              class="script-input"
            />
          </el-form-item>
          <el-form-item>
            <el-button type="primary" :loading="running" @click="run">执行</el-button>
            <el-button @click="clearOutput">清空输出</el-button>
          </el-form-item>
        </el-form>
      </div>

      <div class="output-section">
        <div class="output-header">
          <span class="output-title">执行结果</span>
          <span v-if="lastNodeLabel" class="output-node">{{ lastNodeLabel }}</span>
        </div>
        <pre class="output-content">{{ output }}</pre>
        <div v-if="!output && !running" class="output-placeholder">选择节点、填写脚本后点击「执行」查看输出</div>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, onMounted } from 'vue'
import { ElMessage } from 'element-plus'
import { nodeApi } from '../api'

const nodeList = ref([])
const nodeId = ref(null)
const workDir = ref('')
const script = ref('')
const running = ref(false)
const output = ref('')
const lastNodeLabel = ref('')

function loadNodes() {
  nodeApi.list().then((res) => {
    if (res.data.code === 0) nodeList.value = res.data.data || []
    if (nodeList.value.length && !nodeId.value) nodeId.value = nodeList.value[0].id
  }).catch(() => {})
}

function run() {
  if (!nodeId.value) {
    ElMessage.warning('请选择节点')
    return
  }
  if (!script.value?.trim()) {
    ElMessage.warning('请输入脚本内容')
    return
  }
  const n = nodeList.value.find((x) => x.id === nodeId.value)
  lastNodeLabel.value = n ? `${n.hostname} (${n.ip})` : ''
  output.value = ''
  running.value = true
  nodeApi.exec(nodeId.value, { work_dir: workDir.value?.trim() || '', script: script.value })
    .then((res) => {
      if (res.data.code !== 0) {
        output.value = res.data.msg || '执行失败'
        return
      }
      const d = res.data.data
      output.value = d.output != null ? d.output : (d.error ? `Error: ${d.error}` : '')
      if (d.ok === false && d.error) {
        output.value = (output.value ? output.value + '\n' : '') + 'Error: ' + d.error
      }
    })
    .catch((e) => {
      output.value = e.response?.data?.msg || e.message || '请求失败'
    })
    .finally(() => { running.value = false })
}

function clearOutput() {
  output.value = ''
  lastNodeLabel.value = ''
}

onMounted(loadNodes)
</script>

<style scoped>
.remote-exec-page { max-width: 960px; }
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
.exec-form { margin-bottom: var(--space-xl); }
.script-input :deep(textarea) { font-family: ui-monospace, monospace; font-size: 13px; }
.output-section {
  border-top: 1px solid var(--color-border-light);
  padding-top: var(--space-lg);
}
.output-header { display: flex; align-items: center; gap: var(--space-sm); margin-bottom: var(--space-sm); }
.output-title { font-weight: 600; color: var(--color-text); }
.output-node { font-size: 12px; color: var(--color-text-tertiary); }
.output-content {
  background: #1e293b;
  color: #e2e8f0;
  padding: var(--space-md);
  border-radius: var(--radius-md);
  font-size: 13px;
  line-height: 1.5;
  overflow: auto;
  max-height: 400px;
  white-space: pre-wrap;
  word-break: break-all;
  margin: 0;
}
.output-placeholder {
  color: var(--color-text-tertiary);
  font-size: 13px;
  padding: var(--space-lg);
  text-align: center;
}
</style>
