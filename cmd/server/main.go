package main

import (
	"cloud-monitor/api/router"
	"cloud-monitor/internal/alert"
	"cloud-monitor/internal/analyzer"
	"cloud-monitor/internal/collector"
	"cloud-monitor/internal/storage"
	"cloud-monitor/pkg/config"
	"cloud-monitor/pkg/logger"
	"context"
	"fmt"
	"net/http"
	"os"
	"path/filepath"

	"github.com/gin-gonic/gin"
)

func main() {
	workDir, _ := os.Getwd()
	// 若从 cmd/server 运行，则工作目录为项目根上一级，需回退到根
	if filepath.Base(workDir) == "server" {
		workDir = filepath.Dir(workDir)
		if filepath.Base(workDir) == "cmd" {
			workDir = filepath.Dir(workDir)
		}
	}
	configPath := filepath.Join(workDir, "config", "config.yaml")
	if err := config.Load(configPath); err != nil {
		logger.Info.Println("no config file, use defaults")
	}
	config.Init()

	if err := storage.Init(); err != nil {
		logger.Error.Println("init db:", err)
		os.Exit(1)
	}
	storage.Seed()
	go storage.DemoMetricsRefresh()

	metricCh := make(chan storage.Metric, 64)
	alert.Subscribe(alert.BroadcastAlert)
	alert.Subscribe(alert.FireWebhooks)
	ana := analyzer.New(nil)
	ana.Start(context.Background(), metricCh)

	col := collector.New(func(snap collector.MetricSnapshot) {
		if snap.Err != nil {
			_ = storage.UpdateNodeStatus(snap.NodeID, storage.NodeStatusOffline)
			_ = alert.Emit(&storage.Alert{
				NodeID:     snap.NodeID,
				AlertType:  storage.AlertTypeOffline,
				AlertLevel: storage.AlertLevelCritical,
				Message:    "节点离线或采集失败",
			})
			return
		}
		_ = storage.UpdateNodeStatus(snap.NodeID, storage.NodeStatusOnline)
		m := &storage.Metric{
			NodeID:      snap.NodeID,
			CPUUsage:    snap.CPUUsage,
			MemoryUsage: snap.MemoryUsage,
			DiskUsage:   snap.DiskUsage,
			NetworkIn:   snap.NetworkIn,
			NetworkOut:  snap.NetworkOut,
		}
		if err := storage.SaveMetric(m); err != nil {
			return
		}
		select {
		case metricCh <- *m:
		default:
		}
	})
	col.Start(context.Background())

	gin.SetMode(config.Cfg.Server.Mode)
	r := gin.New()
	r.Use(gin.Recovery())
	router.Setup(r)
	router.RegisterStatic(r, workDir)

	addr := fmt.Sprintf(":%d", config.Cfg.Server.Port)
	logger.Info.Println("server listen", addr)
	if err := http.ListenAndServe(addr, r); err != nil {
		logger.Error.Println("server:", err)
		os.Exit(1)
	}
}
