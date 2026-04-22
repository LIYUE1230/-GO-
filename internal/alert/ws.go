package alert

import (
	"cloud-monitor/internal/storage"
	"net/http"
	"sync"

	"github.com/gorilla/websocket"
)

var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool {
		return true
	},
}

type hub struct {
	conns map[*wsConn]struct{}
	mu    sync.RWMutex
}

type wsConn struct {
	conn *websocket.Conn
	send chan []byte
}

var defaultHub = &hub{conns: make(map[*wsConn]struct{})}

func (h *hub) add(c *wsConn) {
	h.mu.Lock()
	h.conns[c] = struct{}{}
	h.mu.Unlock()
}

func (h *hub) remove(c *wsConn) {
	h.mu.Lock()
	delete(h.conns, c)
	h.mu.Unlock()
	close(c.send)
}

func (h *hub) broadcast(data []byte) {
	h.mu.RLock()
	defer h.mu.RUnlock()
	for c := range h.conns {
		select {
		case c.send <- data:
		default:
		}
	}
}

// ServeWS 处理 WebSocket 连接，用于推送告警
func ServeWS(w http.ResponseWriter, r *http.Request) {
	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		return
	}
	c := &wsConn{conn: conn, send: make(chan []byte, 32)}
	defaultHub.add(c)
	defer defaultHub.remove(c)

	go c.writePump()
	c.readPump()
}

func (c *wsConn) readPump() {
	defer c.conn.Close()
	for {
		if _, _, err := c.conn.ReadMessage(); err != nil {
			return
		}
	}
}

func (c *wsConn) writePump() {
	for data := range c.send {
		if err := c.conn.WriteMessage(websocket.TextMessage, data); err != nil {
			return
		}
	}
}

// BroadcastAlert 向所有已连接前端推送一条告警
func BroadcastAlert(a storage.Alert) {
	payload := PayloadFromAlert(a)
	data, err := payload.Marshal()
	if err != nil {
		return
	}
	defaultHub.broadcast(data)
}
