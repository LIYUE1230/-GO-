package analyzer

import (
	"cloud-monitor/internal/alert"
	"cloud-monitor/internal/storage"
	"cloud-monitor/pkg/config"
	"cloud-monitor/pkg/logger"
	"context"
	"sync"
)

type Analyzer struct {
	onAlert func(storage.Alert)
	stop    context.CancelFunc
	wg      sync.WaitGroup
}

func New(onAlert func(storage.Alert)) *Analyzer {
	return &Analyzer{onAlert: onAlert}
}

func (a *Analyzer) Start(ctx context.Context, metricCh <-chan storage.Metric) {
	ctx, a.stop = context.WithCancel(ctx)
	a.wg.Add(1)
	go func() {
		defer a.wg.Done()
		for {
			select {
			case <-ctx.Done():
				return
			case m, ok := <-metricCh:
				if !ok {
					return
				}
				a.check(m)
			}
		}
	}()
}

func (a *Analyzer) Stop() {
	if a.stop != nil {
		a.stop()
	}
	a.wg.Wait()
}

func (a *Analyzer) check(m storage.Metric) {
	rules, _ := storage.ListEnabledAlertRules()
	hasRule := map[string]bool{}
	for i := range rules {
		a.checkRule(m, &rules[i])
		hasRule[rules[i].MetricType] = true
	}
	// 某类型无自定义规则时用配置默认阈值
	cfg := config.Cfg.Analyzer
	if !hasRule[storage.AlertTypeCPU] && m.CPUUsage > float64(cfg.CPUThreshold) {
		a.emit(storage.Alert{NodeID: m.NodeID, AlertType: storage.AlertTypeCPU, AlertLevel: storage.AlertLevelCritical, Message: "CPU 使用率过高"})
	}
	if !hasRule[storage.AlertTypeMemory] && m.MemoryUsage > float64(cfg.MemoryThreshold) {
		a.emit(storage.Alert{NodeID: m.NodeID, AlertType: storage.AlertTypeMemory, AlertLevel: storage.AlertLevelCritical, Message: "内存使用率过高"})
	}
	if !hasRule[storage.AlertTypeDisk] && m.DiskUsage > 0 && m.DiskUsage > (100-float64(cfg.DiskThreshold)) {
		a.emit(storage.Alert{NodeID: m.NodeID, AlertType: storage.AlertTypeDisk, AlertLevel: storage.AlertLevelWarning, Message: "磁盘剩余空间不足"})
	}
}

func (a *Analyzer) checkRule(m storage.Metric, r *storage.AlertRule) {
	var val float64
	var alertType string
	switch r.MetricType {
	case storage.AlertTypeCPU:
		val, alertType = m.CPUUsage, storage.AlertTypeCPU
	case storage.AlertTypeMemory:
		val, alertType = m.MemoryUsage, storage.AlertTypeMemory
	case storage.AlertTypeDisk:
		val, alertType = m.DiskUsage, storage.AlertTypeDisk
	default:
		return
	}
	hit := false
	if r.Operator == "gt" && val > r.Threshold {
		hit = true
	} else if r.Operator == "lt" && val > 0 && val < r.Threshold {
		hit = true
	}
	if !hit {
		return
	}
	msg := r.MessageTpl
	if msg == "" {
		msg = r.Name
	}
	a.emit(storage.Alert{
		NodeID:     m.NodeID,
		AlertType:  alertType,
		AlertLevel: r.AlertLevel,
		Message:    msg,
	})
}


func (a *Analyzer) emit(al storage.Alert) {
	if err := alert.Emit(&al); err != nil {
		logger.Error.Println("emit alert:", err)
		return
	}
	if a.onAlert != nil {
		a.onAlert(al)
	}
}
