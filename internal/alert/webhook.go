package alert

import (
	"bytes"
	"cloud-monitor/internal/storage"
	"cloud-monitor/pkg/logger"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"
)

// FireWebhooks 向所有启用的 Webhook 推送告警（钉钉 markdown 格式）
func FireWebhooks(a storage.Alert) {
	configs, err := storage.ListEnabledWebhookConfigs()
	if err != nil || len(configs) == 0 {
		return
	}
	nodeInfo := ""
	if n, _ := storage.GetNodeByID(a.NodeID); n != nil {
		nodeInfo = n.Hostname + " (" + n.IP + ")"
	}
	createTime := a.CreateTime.Format("2006-01-02 15:04:05")

	levelLabel := "警告"
	if a.AlertLevel == storage.AlertLevelCritical {
		levelLabel = "严重"
	}
	mdText := fmt.Sprintf(
		"## 云监控告警\n- **等级**: %s\n- **类型**: %s\n- **消息**: %s\n- **节点**: %s\n- **时间**: %s",
		levelLabel, a.AlertType, a.Message, nodeInfo, createTime,
	)
	dingPayload := map[string]interface{}{
		"msgtype": "markdown",
		"markdown": map[string]string{
			"title": "云监控告警",
			"text":  mdText,
		},
	}
	defaultBody, _ := json.Marshal(dingPayload)

	for _, w := range configs {
		if w.URL == "" {
			continue
		}
		body := defaultBody
		if strings.TrimSpace(w.Template) != "" {
			body = []byte(renderWebhookTemplate(w.Template, a, nodeInfo, createTime))
		}
		go postWebhook(w.URL, body, w.Name)
	}
}

func renderWebhookTemplate(tpl string, a storage.Alert, nodeInfo, createTime string) string {
	tpl = strings.ReplaceAll(tpl, "{{.AlertLevel}}", a.AlertLevel)
	tpl = strings.ReplaceAll(tpl, "{{.AlertType}}", a.AlertType)
	tpl = strings.ReplaceAll(tpl, "{{.Message}}", a.Message)
	tpl = strings.ReplaceAll(tpl, "{{.NodeInfo}}", nodeInfo)
	tpl = strings.ReplaceAll(tpl, "{{.CreateTime}}", createTime)
	tpl = strings.ReplaceAll(tpl, "{{.NodeID}}", fmt.Sprintf("%d", a.NodeID))
	return tpl
}

func postWebhook(url string, body []byte, name string) {
	client := &http.Client{Timeout: 10 * time.Second}
	req, err := http.NewRequest(http.MethodPost, url, bytes.NewReader(body))
	if err != nil {
		logger.Error.Println("webhook", name, "new request:", err)
		return
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := client.Do(req)
	if err != nil {
		logger.Warn.Println("webhook", name, "post failed:", err)
		return
	}
	resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		logger.Warn.Printf("webhook %s status %d", name, resp.StatusCode)
	}
}
