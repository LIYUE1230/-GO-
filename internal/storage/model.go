package storage

import (
	"time"

	"gorm.io/gorm"
)

const (
	NodeStatusOnline  = "online"
	NodeStatusOffline = "offline"
)

type Node struct {
	ID         uint           `gorm:"primaryKey" json:"id"`
	Hostname   string         `gorm:"size:128" json:"hostname"`
	IP         string         `gorm:"size:64;index" json:"ip"`
	SSHPort    int            `gorm:"column:ssh_port" json:"ssh_port"`
	Username   string         `gorm:"size:64" json:"username"`
	Password   string         `gorm:"size:256" json:"-"`
	Status     string         `gorm:"size:32;index" json:"status"`
	CreateTime time.Time      `gorm:"column:create_time;autoCreateTime" json:"create_time"`
	DeletedAt  gorm.DeletedAt `gorm:"index" json:"-"`
}

func (Node) TableName() string {
	return "nodes"
}

type Metric struct {
	ID           uint      `gorm:"primaryKey" json:"id"`
	NodeID       uint      `gorm:"column:node_id;index" json:"node_id"`
	CPUUsage     float64   `gorm:"column:cpu_usage" json:"cpu_usage"`
	MemoryUsage  float64   `gorm:"column:memory_usage" json:"memory_usage"`
	DiskUsage    float64   `gorm:"column:disk_usage" json:"disk_usage"`
	NetworkIn    uint64    `gorm:"column:network_in" json:"network_in"`
	NetworkOut   uint64    `gorm:"column:network_out" json:"network_out"`
	CreateTime   time.Time `gorm:"column:create_time;autoCreateTime" json:"create_time"`
}

func (Metric) TableName() string {
	return "metrics"
}

const (
	AlertLevelWarning  = "warning"
	AlertLevelCritical = "critical"
	AlertTypeCPU       = "cpu"
	AlertTypeMemory    = "memory"
	AlertTypeDisk      = "disk"
	AlertTypeOffline   = "offline"
)

type Alert struct {
	ID         uint      `gorm:"primaryKey" json:"id"`
	NodeID     uint      `gorm:"column:node_id;index" json:"node_id"`
	AlertType  string    `gorm:"column:alert_type;size:32" json:"alert_type"`
	AlertLevel string    `gorm:"column:alert_level;size:32" json:"alert_level"`
	Message    string    `gorm:"size:512" json:"message"`
	CreateTime time.Time `gorm:"column:create_time;autoCreateTime" json:"create_time"`
}

func (Alert) TableName() string {
	return "alerts"
}

// AlertRule 自定义告警规则
type AlertRule struct {
	ID            uint      `gorm:"primaryKey" json:"id"`
	Name          string    `gorm:"size:128" json:"name"`
	MetricType    string    `gorm:"column:metric_type;size:32" json:"metric_type"`   // cpu / memory / disk
	Operator      string    `gorm:"size:8" json:"operator"`                         // gt / lt
	Threshold     float64   `gorm:"column:threshold" json:"threshold"`              // 阈值，如 90 表示 90%
	AlertLevel    string    `gorm:"column:alert_level;size:32" json:"alert_level"`   // warning / critical
	MessageTpl    string    `gorm:"column:message_tpl;size:256" json:"message_tpl"`  // 告警消息模板，可选
	Enabled       bool      `gorm:"column:enabled" json:"enabled"`
	CreateTime    time.Time `gorm:"column:create_time;autoCreateTime" json:"create_time"`
}

func (AlertRule) TableName() string {
	return "alert_rules"
}

// WebhookConfig 告警 Webhook 通知配置
type WebhookConfig struct {
	ID         uint      `gorm:"primaryKey" json:"id"`
	Name       string    `gorm:"size:128" json:"name"`
	URL        string    `gorm:"column:url;size:512" json:"url"`
	Template   string    `gorm:"size:1024" json:"template"` // 可选，自定义告警正文模板
	Enabled    bool      `gorm:"column:enabled" json:"enabled"`
	CreateTime time.Time `gorm:"column:create_time;autoCreateTime" json:"create_time"`
}

func (WebhookConfig) TableName() string {
	return "webhook_configs"
}
