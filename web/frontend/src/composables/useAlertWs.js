import { onMounted, onUnmounted } from 'vue'
import { ElMessage } from 'element-plus'

function getWsUrl() {
  if (import.meta.env.DEV) return 'ws://127.0.0.1:8080/ws/alert'
  const p = window.location.protocol === 'https:' ? 'wss:' : 'ws:'
  return `${p}//${window.location.host}/ws/alert`
}

export function useAlertWs() {
  let ws = null
  let timer = null

  function connect() {
    const url = getWsUrl()
    ws = new WebSocket(url)
    ws.onmessage = (ev) => {
      try {
        const d = JSON.parse(ev.data)
        ElMessage({
          type: d.alert_level === 'critical' ? 'error' : 'warning',
          message: `[${d.alert_type}] ${d.message}`,
          duration: 5000,
        })
      } catch (_) {}
    }
    ws.onclose = () => {
      timer = setTimeout(connect, 5000)
    }
  }

  onMounted(connect)
  onUnmounted(() => {
    if (timer) clearTimeout(timer)
    if (ws) ws.close()
  })
}
