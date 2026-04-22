package alert

import (
	"cloud-monitor/internal/storage"
	"cloud-monitor/pkg/logger"
	"encoding/json"
	"sync"
)

var (
	subs   []func(storage.Alert)
	subsMu sync.RWMutex
)

// Emit 写入告警表并通知所有订阅者（如 WebSocket）
func Emit(a *storage.Alert) error {
	if err := storage.CreateAlert(a); err != nil {
		return err
	}
	logger.Warn.Printf("alert: node_id=%d type=%s level=%s msg=%s", a.NodeID, a.AlertType, a.AlertLevel, a.Message)
	subsMu.RLock()
	for _, f := range subs {
		f(*a)
	}
	subsMu.RUnlock()
	return nil
}

// Subscribe 注册告警回调（前端 WebSocket 会通过这里推送）
func Subscribe(f func(storage.Alert)) {
	subsMu.Lock()
	subs = append(subs, f)
	subsMu.Unlock()
}

// AlertPayload 推送给前端的结构
type AlertPayload struct {
	ID         uint   `json:"id"`
	NodeID     uint   `json:"node_id"`
	AlertType  string `json:"alert_type"`
	AlertLevel string `json:"alert_level"`
	Message    string `json:"message"`
	CreateTime string `json:"create_time"`
}

func PayloadFromAlert(a storage.Alert) AlertPayload {
	return AlertPayload{
		ID:         a.ID,
		NodeID:     a.NodeID,
		AlertType:  a.AlertType,
		AlertLevel: a.AlertLevel,
		Message:    a.Message,
		CreateTime: a.CreateTime.Format("2006-01-02 15:04:05"),
	}
}

func (p AlertPayload) Marshal() ([]byte, error) {
	return json.Marshal(p)
}
