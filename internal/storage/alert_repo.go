package storage

import "time"

func CreateAlert(a *Alert) error {
	return DB.Create(a).Error
}

func ListAlerts(limit int) ([]Alert, error) {
	if limit <= 0 {
		limit = 100
	}
	var list []Alert
	err := DB.Order("create_time DESC").Limit(limit).Find(&list).Error
	return list, err
}

func CountAlertsSince(t time.Time) (int64, error) {
	var c int64
	err := DB.Model(&Alert{}).Where("create_time >= ?", t).Count(&c).Error
	return c, err
}

func CountAlertsByLevel(level string) (int64, error) {
	var c int64
	err := DB.Model(&Alert{}).Where("alert_level = ?", level).Count(&c).Error
	return c, err
}

// AlertWithNode 关联节点信息返回
type AlertWithNode struct {
	Alert
	Hostname string `json:"hostname"`
	IP       string `json:"ip"`
}

func ListAlertsWithNode(limit int) ([]AlertWithNode, error) {
	return ListAlertsWithNodeFilter(limit, "", nil, nil)
}

// ListAlertsWithNodeFilter 支持按等级、时间范围筛选
func ListAlertsWithNodeFilter(limit int, level string, startTime, endTime *time.Time) ([]AlertWithNode, error) {
	if limit <= 0 {
		limit = 100
	}
	q := DB.Model(&Alert{}).Order("create_time DESC").Limit(limit)
	if level != "" {
		q = q.Where("alert_level = ?", level)
	}
	if startTime != nil {
		q = q.Where("create_time >= ?", *startTime)
	}
	if endTime != nil {
		q = q.Where("create_time <= ?", *endTime)
	}
	var alerts []Alert
	if err := q.Find(&alerts).Error; err != nil {
		return nil, err
	}
	out := make([]AlertWithNode, 0, len(alerts))
	for _, a := range alerts {
		n, _ := GetNodeByID(a.NodeID)
		hostname := ""
		ip := ""
		if n != nil {
			hostname = n.Hostname
			ip = n.IP
		}
		out = append(out, AlertWithNode{Alert: a, Hostname: hostname, IP: ip})
	}
	return out, nil
}

