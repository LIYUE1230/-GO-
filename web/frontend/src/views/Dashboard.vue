<template>
  <div class="dashboard page-container">
    <div class="page-header">
      <h1 class="page-title">资源概览</h1>
      <div class="header-toolbar">
        <el-select
          v-model="selectedNodeId"
          placeholder="选择节点"
          class="node-select"
          size="default"
          @change="onNodeChange"
        >
          <el-option label="全部节点（汇总）" value="all" />
          <el-option
            v-for="n in nodeList"
            :key="n.id"
            :label="`${n.hostname} (${n.ip})`"
            :value="n.id"
          />
        </el-select>
      </div>
    </div>

    <div class="stats-grid">
      <div class="stat-card stat-total">
        <div class="stat-content">
          <span class="stat-value">{{ dashboard.node_total ?? '-' }}</span>
          <span class="stat-label">节点总数</span>
        </div>
      </div>
      <div class="stat-card stat-online">
        <div class="stat-content">
          <span class="stat-value">{{ dashboard.online_total ?? '-' }}</span>
          <span class="stat-label">在线节点</span>
        </div>
      </div>
      <div class="stat-card stat-alert">
        <div class="stat-content">
          <span class="stat-value">{{ dashboard.alert_24h ?? '-' }}</span>
          <span class="stat-label">24h 告警</span>
        </div>
      </div>
      <div class="stat-card stat-cycle">
        <div class="stat-content">
          <span class="stat-value">5s</span>
          <span class="stat-label">采集周期</span>
        </div>
      </div>
    </div>

    <div class="section-title">最新资源</div>
    <div class="metrics-card">
      <el-table :data="displayMetrics" stripe>
            <el-table-column v-if="selectedNodeId === 'all'" prop="node_id" label="节点ID" width="80" />
            <el-table-column v-if="selectedNodeId === 'all'" label="节点" width="160">
              <template #default="{ row }">{{ nodeLabel(row.node_id) }}</template>
            </el-table-column>
            <el-table-column label="CPU" width="100">
              <template #default="{ row }">{{ row.cpu_usage != null ? row.cpu_usage.toFixed(1) + '%' : '-' }}</template>
            </el-table-column>
            <el-table-column label="内存" width="100">
              <template #default="{ row }">{{ row.memory_usage != null ? row.memory_usage.toFixed(1) + '%' : '-' }}</template>
            </el-table-column>
            <el-table-column label="磁盘" width="100">
              <template #default="{ row }">{{ row.disk_usage != null ? row.disk_usage.toFixed(1) + '%' : '-' }}</template>
            </el-table-column>
            <el-table-column label="入站流量" width="100">
              <template #default="{ row }">{{ formatBytes(row.network_in) }}</template>
            </el-table-column>
            <el-table-column label="出站流量" width="100">
              <template #default="{ row }">{{ formatBytes(row.network_out) }}</template>
            </el-table-column>
            <el-table-column label="采集时间" width="160">
              <template #default="{ row }">{{ formatMetricTime(row.create_time) }}</template>
            </el-table-column>
      </el-table>
    </div>

    <div class="section-title">趋势图表</div>
    <div class="chart-grid">
      <div class="chart-card">
        <div class="chart-header">
          <span class="chart-title">CPU 使用率</span>
          <span class="chart-sub">{{ selectedNodeId === 'all' ? '全部节点平均' : '当前节点' }}</span>
          <el-select v-model="chartTimeCpu" class="chart-time-select" size="small" @change="loadChartsData">
              <el-option label="30分钟" value="30m" />
              <el-option label="1小时" value="1h" />
              <el-option label="2小时" value="2h" />
              <el-option label="6小时" value="6h" />
              <el-option label="24小时" value="24h" />
          </el-select>
        </div>
        <div ref="cpuChartRef" class="chart-inner"></div>
      </div>

      <div class="chart-card">
        <div class="chart-header">
          <span class="chart-title">内存使用率</span>
          <span class="chart-sub">{{ selectedNodeId === 'all' ? '全部节点平均' : '当前节点' }}</span>
          <el-select v-model="chartTimeMem" class="chart-time-select" size="small" @change="loadChartsData">
              <el-option label="30分钟" value="30m" />
              <el-option label="1小时" value="1h" />
              <el-option label="2小时" value="2h" />
              <el-option label="6小时" value="6h" />
              <el-option label="24小时" value="24h" />
          </el-select>
        </div>
        <div ref="memChartRef" class="chart-inner"></div>
      </div>

      <div class="chart-card">
        <div class="chart-header">
          <span class="chart-title">磁盘使用率</span>
          <span class="chart-sub">{{ selectedNodeId === 'all' ? '全部节点平均' : '当前节点' }}</span>
          <el-select v-model="chartTimeDisk" class="chart-time-select" size="small" @change="loadChartsData">
              <el-option label="30分钟" value="30m" />
              <el-option label="1小时" value="1h" />
              <el-option label="2小时" value="2h" />
              <el-option label="6小时" value="6h" />
              <el-option label="24小时" value="24h" />
          </el-select>
        </div>
        <div ref="diskChartRef" class="chart-inner"></div>
      </div>

      <div class="chart-card">
        <div class="chart-header">
          <span class="chart-title">节点状态分布</span>
        </div>
        <div ref="nodePieRef" class="chart-inner"></div>
      </div>
    </div>

  </div>
</template>

<script setup>
import { ref, computed, onMounted, onUnmounted, watch } from 'vue'
import * as echarts from 'echarts'
import { metricApi, nodeApi } from '../api'

const dashboard = ref({})
const nodeList = ref([])
const selectedNodeId = ref('all')

const chartTimeCpu = ref('1h')
const chartTimeMem = ref('1h')
const chartTimeDisk = ref('1h')

function getRangeForPreset(preset) {
  const end = new Date()
  let ms = 60 * 60 * 1000
  if (preset === '30m') ms = 30 * 60 * 1000
  else if (preset === '2h') ms = 2 * 60 * 60 * 1000
  else if (preset === '6h') ms = 6 * 60 * 60 * 1000
  else if (preset === '24h') ms = 24 * 60 * 60 * 1000
  const start = new Date(end.getTime() - ms)
  return [start, end]
}

function getUnionOpts() {
  const ranges = [
    getRangeForPreset(chartTimeCpu.value),
    getRangeForPreset(chartTimeMem.value),
    getRangeForPreset(chartTimeDisk.value),
  ]
  let minStart = ranges[0][0].getTime()
  let maxEnd = ranges[0][1].getTime()
  for (const [s, e] of ranges) {
    if (s.getTime() < minStart) minStart = s.getTime()
    if (e.getTime() > maxEnd) maxEnd = e.getTime()
  }
  return {
    start_time: new Date(minStart).toISOString(),
    end_time: new Date(maxEnd).toISOString(),
  }
}

const cpuChartRef = ref(null)
const memChartRef = ref(null)
const diskChartRef = ref(null)
const nodePieRef = ref(null)
let cpuChart, memChart, diskChart, nodePieChart
let timer

const currentNodeLabel = computed(() => {
  if (selectedNodeId.value === 'all') return ''
  const n = nodeList.value.find((x) => x.id === selectedNodeId.value)
  return n ? `${n.hostname} (${n.ip})` : `节点 ${selectedNodeId.value}`
})

const displayMetrics = computed(() => {
  const list = dashboard.value.metrics || []
  if (selectedNodeId.value === 'all') return list
  return list.filter((m) => m.node_id === selectedNodeId.value)
})

function nodeLabel(nodeId) {
  const n = nodeList.value.find((x) => x.id === nodeId)
  return n ? `${n.hostname} (${n.ip})` : `节点 ${nodeId}`
}

function formatBytes(v) {
  if (v == null || v === 0) return '-'
  if (v < 1024) return v + ' B'
  if (v < 1024 * 1024) return (v / 1024).toFixed(1) + ' KB'
  return (v / (1024 * 1024)).toFixed(1) + ' MB'
}

function formatMetricTime(t) {
  if (!t) return '-'
  const d = new Date(t)
  const m = String(d.getMonth() + 1).padStart(2, '0')
  const day = String(d.getDate()).padStart(2, '0')
  const h = String(d.getHours()).padStart(2, '0')
  const min = String(d.getMinutes()).padStart(2, '0')
  return `${m}-${day} ${h}:${min}`
}

function fetchDashboard() {
  return metricApi.dashboard().then((res) => {
    if (res.data.code === 0) dashboard.value = res.data.data
  }).catch(() => {})
}

function fetchNodes() {
  return nodeApi.list().then((res) => {
    if (res.data.code === 0) nodeList.value = res.data.data || []
  }).catch(() => {})
}

function onNodeChange() {
  loadChartsData()
}

function disposeTrendCharts() {
  cpuChart?.dispose()
  memChart?.dispose()
  diskChart?.dispose()
  cpuChart = null
  memChart = null
  diskChart = null
}

// 按时间段过滤指标（用于单图展示）
function filterMetricsByRange(metrics, preset) {
  if (!metrics?.length) return []
  const [start, end] = getRangeForPreset(preset)
  const tStart = start.getTime()
  const tEnd = end.getTime()
  return metrics.filter((m) => {
    const t = new Date(m.create_time).getTime()
    return t >= tStart && t <= tEnd
  })
}

// 统一拉取数据后按各图时间段过滤并渲染
function loadChartsData() {
  const opts = getUnionOpts()
  if (selectedNodeId.value === 'all') {
    const ids = (dashboard.value.metrics || []).map((m) => m.node_id)
    const uniq = [...new Set(ids)]
    if (!uniq.length) {
      setChartsNoData()
      return
    }
    Promise.all(uniq.map((id) => metricApi.history(id, opts)))
      .then((results) => {
        const all = results
          .filter((r) => r.data.code === 0 && r.data.data?.length)
          .flatMap((r) => r.data.data)
        if (!all.length) {
          setChartsNoData()
          return
        }
        const merged = mergeMetricsByTime(all)
        applyHistoryPerChart(merged)
      })
      .catch(() => setChartsNoData())
  } else {
    metricApi.history(selectedNodeId.value, opts).then((res) => {
      if (res.data.code !== 0) {
        setChartsNoData()
        return
      }
      const data = res.data.data || []
      applyHistoryPerChart(data)
    }).catch(() => setChartsNoData())
  }
}

function setChartsNoData() {
  applyHistoryPerChart([])
}

// 按 5 秒对齐时间，同一时间点取多节点平均值
function mergeMetricsByTime(metrics) {
  const BUCKET_MS = 5000
  const buckets = new Map()
  for (const m of metrics) {
    const t = new Date(m.create_time).getTime()
    const key = Math.floor(t / BUCKET_MS) * BUCKET_MS
    if (!buckets.has(key)) {
      buckets.set(key, { cpu: [], mem: [], disk: [], time: new Date(key).toISOString() })
    }
    const b = buckets.get(key)
    if (m.cpu_usage != null) b.cpu.push(m.cpu_usage)
    if (m.memory_usage != null) b.mem.push(m.memory_usage)
    if (m.disk_usage != null) b.disk.push(m.disk_usage)
  }
  const sorted = [...buckets.entries()].sort((a, b) => a[0] - b[0])
  return sorted.map(([, b]) => ({
    create_time: b.time,
    cpu_usage: b.cpu.length ? b.cpu.reduce((s, v) => s + v, 0) / b.cpu.length : null,
    memory_usage: b.mem.length ? b.mem.reduce((s, v) => s + v, 0) / b.mem.length : null,
    disk_usage: b.disk.length ? b.disk.reduce((s, v) => s + v, 0) / b.disk.length : null,
  }))
}

const noDataOption = {
  graphic: {
    type: 'text',
    left: 'center',
    top: 'middle',
    style: { text: '暂无数据', fontSize: 14, fill: '#94a3b8' },
  },
  xAxis: { type: 'time' },
  series: [{ data: [] }],
}

// 使用时间轴，data 为 [[timestamp, value], ...]，并固定横坐标为该时间段的 min/max
function setChartData(chart, dataPairs, preset) {
  if (!chart) return
  const [rangeStart, rangeEnd] = getRangeForPreset(preset)
  const tMin = rangeStart.getTime()
  const tMax = rangeEnd.getTime()
  if (!dataPairs?.length) {
    chart.setOption(noDataOption)
    return
  }
  chart.setOption({
    graphic: undefined,
    xAxis: {
      type: 'time',
      min: tMin,
      max: tMax,
      axisLabel: { formatter: '{HH}:{mm}' },
    },
    series: [{ data: dataPairs }],
  })
}

function initTrendCharts() {
  const baseOption = {
    tooltip: { trigger: 'axis', axisPointer: { type: 'cross' } },
    grid: { left: 48, right: 16, top: 24, bottom: 24 },
    xAxis: { type: 'time', axisLabel: { formatter: '{HH}:{mm}' } },
    yAxis: { type: 'value', max: 100, axisLabel: { formatter: '{value}%' } },
  }
  const colors = { cpu: '#7928ca', mem: '#3182ce', disk: '#805ad5' }
  if (cpuChartRef.value && !cpuChart) {
    cpuChart = echarts.init(cpuChartRef.value)
    cpuChart.setOption({ ...baseOption, series: [{ name: 'CPU', type: 'line', smooth: true, data: [], itemStyle: { color: colors.cpu } }] })
  }
  if (memChartRef.value && !memChart) {
    memChart = echarts.init(memChartRef.value)
    memChart.setOption({ ...baseOption, series: [{ name: '内存', type: 'line', smooth: true, data: [], itemStyle: { color: colors.mem } }] })
  }
  if (diskChartRef.value && !diskChart) {
    diskChart = echarts.init(diskChartRef.value)
    diskChart.setOption({ ...baseOption, series: [{ name: '磁盘', type: 'line', smooth: true, data: [], itemStyle: { color: colors.disk } }] })
  }
}

function initPieChart() {
  if (nodePieRef.value && !nodePieChart) {
    nodePieChart = echarts.init(nodePieRef.value)
    nodePieChart.setOption({
      tooltip: { trigger: 'item' },
      legend: { bottom: 8 },
      color: ['#7928ca', '#e2e8f0'],
      series: [{
        type: 'pie',
        radius: ['40%', '65%'],
        center: ['50%', '45%'],
        data: [
          { value: 0, name: '在线', itemStyle: { color: '#48bb78' } },
          { value: 0, name: '离线', itemStyle: { color: '#e2e8f0' } },
        ],
      }],
    })
  }
}

function updatePieChart() {
  const d = dashboard.value
  const online = d.online_total ?? 0
  const total = d.node_total ?? 0
  if (nodePieChart) {
    nodePieChart.setOption({
      series: [{ data: [
        { value: online, name: '在线' },
        { value: Math.max(0, total - online), name: '离线' },
      ] }],
    })
  }
}

function applyHistoryPerChart(allMetrics) {
  const cpuList = filterMetricsByRange(allMetrics, chartTimeCpu.value)
  const memList = filterMetricsByRange(allMetrics, chartTimeMem.value)
  const diskList = filterMetricsByRange(allMetrics, chartTimeDisk.value)

  const toTimeValuePairs = (list, getVal) =>
    list
      .filter((m) => getVal(m) != null)
      .map((m) => [new Date(m.create_time).getTime(), Number(getVal(m).toFixed(1))])

  setChartData(cpuChart, toTimeValuePairs(cpuList, (m) => m.cpu_usage), chartTimeCpu.value)
  setChartData(memChart, toTimeValuePairs(memList, (m) => m.memory_usage), chartTimeMem.value)
  setChartData(diskChart, toTimeValuePairs(diskList, (m) => m.disk_usage), chartTimeDisk.value)
}

onMounted(() => {
  fetchNodes()
  fetchDashboard().then(() => {
    updatePieChart()
    onNodeChange()
  })
  setTimeout(() => {
    initPieChart()
    initTrendCharts()
    updatePieChart()
    onNodeChange()
  }, 150)
  timer = setInterval(() => {
    fetchDashboard()
    fetchNodes()
    updatePieChart()
    onNodeChange()
  }, 5000)
})

onUnmounted(() => {
  clearInterval(timer)
  disposeTrendCharts()
  nodePieChart?.dispose()
})
</script>

<style scoped>
.dashboard { max-width: 1440px; }
.page-header { margin-bottom: var(--space-lg); }
.page-title {
  font-size: 20px;
  font-weight: 600;
  color: var(--color-text);
  letter-spacing: -0.02em;
}
.header-toolbar { display: flex; gap: var(--space-sm); }
.node-select { width: 240px; min-width: 240px; }

.section-title {
  font-size: 15px;
  font-weight: 600;
  color: var(--color-text);
  margin: var(--space-xl) 0 var(--space-md);
  padding-left: 12px;
  border-left: 4px solid var(--color-primary);
}

.stats-grid {
  display: grid;
  grid-template-columns: repeat(4, 1fr);
  gap: var(--space-lg);
  margin-bottom: var(--space-lg);
}

.stat-card {
  background: var(--color-bg-elevated);
  border-radius: var(--radius-lg);
  padding: var(--space-lg);
  border: 1px solid var(--color-border-light);
  box-shadow: var(--shadow-md);
  transition: transform 0.2s, box-shadow 0.2s;
}

.stat-card:hover {
  transform: translateY(-2px);
  box-shadow: 0 10px 28px rgba(121, 40, 202, 0.1);
}

.stat-total { border-left: 4px solid var(--color-primary); }
.stat-online { border-left: 4px solid var(--color-success); }
.stat-alert { border-left: 4px solid var(--color-danger); }
.stat-cycle { border-left: 4px solid var(--color-accent); }

.stat-content {
  display: flex;
  flex-direction: column;
  gap: var(--space-xs);
}

.stat-value { font-size: 28px; font-weight: 700; color: var(--color-text); }
.stat-label { font-size: 13px; color: var(--color-text-tertiary); }

.stat-online .stat-value { color: var(--color-success); }
.stat-alert .stat-value { color: var(--color-danger); }
.stat-cycle .stat-value { color: var(--color-primary); }

.metrics-card {
  background: var(--color-bg-elevated);
  border-radius: var(--radius-lg);
  padding: var(--space-lg);
  border: 1px solid var(--color-border-light);
  box-shadow: var(--shadow-md);
  transition: box-shadow 0.2s;
}

.metrics-card:hover {
  box-shadow: 0 10px 28px rgba(121, 40, 202, 0.08);
}

.chart-grid {
  display: grid;
  grid-template-columns: repeat(2, 1fr);
  gap: var(--space-lg);
}

.chart-card {
  background: var(--color-bg-elevated);
  border-radius: var(--radius-lg);
  padding: var(--space-lg);
  border: 1px solid var(--color-border-light);
  box-shadow: var(--shadow-md);
  transition: box-shadow 0.2s;
}

.chart-card:hover {
  box-shadow: 0 10px 28px rgba(121, 40, 202, 0.08);
}

.chart-header {
  display: flex;
  align-items: center;
  gap: var(--space-sm);
  margin-bottom: var(--space-md);
}

.chart-title { font-size: 14px; font-weight: 600; color: var(--color-text); }
.chart-sub { font-size: 12px; color: var(--color-text-tertiary); }
.chart-time-select { width: 100px; margin-left: auto; }
.chart-inner { height: 260px; }

@media (max-width: 1200px) {
  .stats-grid { grid-template-columns: repeat(2, 1fr); }
  .chart-grid { grid-template-columns: 1fr; }
}
</style>
