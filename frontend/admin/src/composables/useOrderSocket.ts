import { onBeforeUnmount, onMounted } from 'vue'
import { ElNotification } from 'element-plus'

// 订单实时提醒：连接后端 /ws/:clientId，收到 type=1 来单 / type=2 催单时弹通知。
export function useOrderSocket(onNewOrder?: () => void) {
  let ws: WebSocket | null = null
  let retry = 0

  function connect() {
    const clientId = Date.now().toString()
    const proto = location.protocol === 'https:' ? 'wss' : 'ws'
    ws = new WebSocket(`${proto}://${location.host}/ws/${clientId}`)

    ws.onmessage = (e) => {
      try {
        const msg = JSON.parse(e.data) as { type: number; orderId: number }
        if (msg.type === 1) {
          ElNotification({ title: '来单提醒', message: `您有新订单（#${msg.orderId}），请及时处理`, type: 'success', duration: 0 })
          onNewOrder?.()
        } else if (msg.type === 2) {
          ElNotification({ title: '催单提醒', message: `订单 #${msg.orderId} 催单了，请尽快处理`, type: 'warning', duration: 0 })
        }
      } catch {
        // 忽略非 JSON 消息
      }
    }

    ws.onclose = () => {
      // 断线重连（最多退避到 30s）。
      retry = Math.min(retry + 1, 6)
      setTimeout(connect, retry * 5000)
    }
  }

  onMounted(connect)
  onBeforeUnmount(() => {
    if (ws) {
      ws.onclose = null
      ws.close()
    }
  })
}
