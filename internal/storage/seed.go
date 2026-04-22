package storage

import (
	"cloud-monitor/pkg/logger"
	"time"
)

// Seed 在数据库为空时写入演示数据，避免页面过于空旷
func Seed() {
	var nodeCount int64
	if DB.Model(&Node{}).Count(&nodeCount); nodeCount > 0 {
		return
	}
	logger.Info.Println("seeding demo data...")

	nodes := []Node{
		{Hostname: "web-01", IP: "192.168.1.101", SSHPort: 22, Username: "root", Password: "demo", Status: NodeStatusOnline},
		{Hostname: "db-01", IP: "192.168.1.102", SSHPort: 22, Username: "root", Password: "demo", Status: NodeStatusOnline},
		{Hostname: "cache-01", IP: "192.168.1.103", SSHPort: 22, Username: "root", Password: "demo", Status: NodeStatusOffline},
	}
	for i := range nodes {
		if err := DB.Create(&nodes[i]).Error; err != nil {
			logger.Error.Println("seed node:", err)
			return
		}
	}

	now := time.Now()
	// 指标分散到近 24 小时（每 15 分钟一个点），保证 30min/1h/2h/6h/24h 均有数据
	for nodeID := 1; nodeID <= 3; nodeID++ {
		for i := 0; i < 96; i++ {
			m := Metric{
				NodeID:      uint(nodeID),
				CPUUsage:    15 + float64(i%20)*3 + float64(nodeID*5),
				MemoryUsage: 40 + float64(i%15) + float64(nodeID*8),
				DiskUsage:   55 + float64(i%10) - float64(nodeID*2),
				NetworkIn:   uint64(1000 + (i%30)*100),
				NetworkOut:  uint64(500 + (i%20)*80),
			}
			if m.DiskUsage < 0 {
				m.DiskUsage = 30
			}
			if m.DiskUsage > 95 {
				m.DiskUsage = 75
			}
			DB.Create(&m)
			// 从 24h 前到 now，每隔 15 分钟
			t := now.Add(-time.Duration(95-i) * 15 * time.Minute)
			DB.Model(&m).Update("create_time", t)
		}
	}

	alerts := []Alert{
		{NodeID: 1, AlertType: AlertTypeCPU, AlertLevel: AlertLevelWarning, Message: "CPU 使用率偏高", CreateTime: now.Add(-2 * time.Hour)},
		{NodeID: 1, AlertType: AlertTypeMemory, AlertLevel: AlertLevelCritical, Message: "内存使用率过高", CreateTime: now.Add(-1 * time.Hour)},
		{NodeID: 2, AlertType: AlertTypeDisk, AlertLevel: AlertLevelWarning, Message: "磁盘剩余空间不足", CreateTime: now.Add(-30 * time.Minute)},
		{NodeID: 3, AlertType: AlertTypeOffline, AlertLevel: AlertLevelCritical, Message: "节点离线或采集失败", CreateTime: now.Add(-15 * time.Minute)},
		{NodeID: 1, AlertType: AlertTypeCPU, AlertLevel: AlertLevelWarning, Message: "CPU 使用率超过阈值", CreateTime: now.Add(-5 * time.Minute)},
	}
	for i := range alerts {
		DB.Create(&alerts[i])
	}

	rules := []AlertRule{
		{Name: "CPU 使用率超 85%", MetricType: AlertTypeCPU, Operator: "gt", Threshold: 85, AlertLevel: AlertLevelWarning, MessageTpl: "CPU 使用率超过 85%", Enabled: true},
		{Name: "内存使用率超 90%", MetricType: AlertTypeMemory, Operator: "gt", Threshold: 90, AlertLevel: AlertLevelCritical, MessageTpl: "内存使用率过高", Enabled: true},
		{Name: "磁盘使用率超 85%", MetricType: AlertTypeDisk, Operator: "gt", Threshold: 85, AlertLevel: AlertLevelWarning, MessageTpl: "磁盘剩余空间不足", Enabled: true},
	}
	for i := range rules {
		DB.Create(&rules[i])
	}
	logger.Info.Println("seed done")
}
