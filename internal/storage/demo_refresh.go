package storage

import (
	"time"
)

// DemoMetricsRefresh 定期为每个节点补一条“当前时间”的指标，避免仅靠种子数据时 30 分钟/1 小时等短区间无数据
func DemoMetricsRefresh() {
	ticker := time.NewTicker(30 * time.Second)
	defer ticker.Stop()
	for range ticker.C {
		nodes, err := ListNodes()
		if err != nil || len(nodes) == 0 {
			continue
		}
		cutoff := time.Now().Add(-20 * time.Second)
		for _, n := range nodes {
			latest, err := LatestMetric(n.ID)
			if err != nil || latest == nil {
				continue
			}
			if latest.CreateTime.Before(cutoff) {
				m := &Metric{
					NodeID:      n.ID,
					CPUUsage:    latest.CPUUsage,
					MemoryUsage: latest.MemoryUsage,
					DiskUsage:   latest.DiskUsage,
					NetworkIn:   latest.NetworkIn,
					NetworkOut:  latest.NetworkOut,
				}
				_ = SaveMetric(m)
			}
		}
	}
}
