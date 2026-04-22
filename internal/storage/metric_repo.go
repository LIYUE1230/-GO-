package storage

import "time"

func SaveMetric(m *Metric) error {
	return DB.Create(m).Error
}

// LatestMetric 取某节点最新一条指标
func LatestMetric(nodeID uint) (*Metric, error) {
	var m Metric
	err := DB.Where("node_id = ?", nodeID).Order("create_time DESC").First(&m).Error
	if err != nil {
		return nil, err
	}
	return &m, nil
}

// MetricsInRange 某节点一段时间内的指标，用于图表
func MetricsInRange(nodeID uint, since time.Time, limit int) ([]Metric, error) {
	if limit <= 0 {
		limit = 100
	}
	var list []Metric
	err := DB.Where("node_id = ? AND create_time >= ?", nodeID, since).
		Order("create_time ASC").Limit(limit).Find(&list).Error
	return list, err
}

// AllNodesLatest 所有节点最新指标，用于仪表盘汇总
func AllNodesLatest() ([]Metric, error) {
	type row struct {
		MaxID uint
	}
	var rows []row
	err := DB.Model(&Metric{}).Select("MAX(id) as max_id").Group("node_id").Find(&rows).Error
	if err != nil {
		return nil, err
	}
	var list []Metric
	for _, r := range rows {
		var m Metric
		if e := DB.First(&m, r.MaxID).Error; e != nil {
			continue
		}
		list = append(list, m)
	}
	return list, nil
}

// RecentMetrics 最近 N 条（按时间倒序），用于折线图
func RecentMetrics(nodeID uint, limit int) ([]Metric, error) {
	if limit <= 0 {
		limit = 60
	}
	var list []Metric
	err := DB.Where("node_id = ?", nodeID).Order("create_time DESC").Limit(limit).Find(&list).Error
	if err != nil {
		return nil, err
	}
	for i, j := 0, len(list)-1; i < j; i, j = i+1, j-1 {
		list[i], list[j] = list[j], list[i]
	}
	return list, nil
}

// MetricsInTimeRange 指定时间范围内的指标，用于按时间段查询
func MetricsInTimeRange(nodeID uint, start, end time.Time) ([]Metric, error) {
	var list []Metric
	err := DB.Where("node_id = ? AND create_time >= ? AND create_time <= ?", nodeID, start, end).
		Order("create_time ASC").Find(&list).Error
	return list, err
}
