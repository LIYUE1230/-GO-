package handler

import (
	"cloud-monitor/internal/storage"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
)

func MetricLatest(c *gin.Context) {
	nodeIDStr := c.Query("node_id")
	if nodeIDStr == "" {
		// 返回所有节点最新指标（仪表盘汇总）
		list, err := storage.AllNodesLatest()
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "msg": err.Error()})
			return
		}
		c.JSON(http.StatusOK, gin.H{"code": 0, "data": list})
		return
	}
	nodeID, err := strconv.ParseUint(nodeIDStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "msg": "invalid node_id"})
		return
	}
	m, err := storage.LatestMetric(uint(nodeID))
	if err != nil {
		c.JSON(http.StatusOK, gin.H{"code": 0, "data": nil})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 0, "data": m})
}

func MetricHistory(c *gin.Context) {
	nodeIDStr := c.Param("id")
	nodeID, err := strconv.ParseUint(nodeIDStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "msg": "invalid id"})
		return
	}
	startStr := c.Query("start_time")
	endStr := c.Query("end_time")
	if startStr != "" && endStr != "" {
		start, e1 := time.Parse(time.RFC3339, startStr)
		end, e2 := time.Parse(time.RFC3339, endStr)
		if e1 == nil && e2 == nil && !end.Before(start) {
			// 结束时间后延 2 分钟，避免客户端/服务端时钟差导致最近数据被排除
			endQuery := end.Add(2 * time.Minute)
			list, err := storage.MetricsInTimeRange(uint(nodeID), start, endQuery)
			if err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "msg": err.Error()})
				return
			}
			// 只返回用户请求范围内的点，避免返回“未来”时间
			if len(list) > 0 {
				out := list[:0]
				for _, m := range list {
					if !m.CreateTime.After(end) {
						out = append(out, m)
					}
				}
				list = out
			}
			c.JSON(http.StatusOK, gin.H{"code": 0, "data": list})
			return
		}
	}
	limit := 60
	if l := c.Query("limit"); l != "" {
		if n, e := strconv.Atoi(l); e == nil && n > 0 && n <= 500 {
			limit = n
		}
	}
	list, err := storage.RecentMetrics(uint(nodeID), limit)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "msg": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 0, "data": list})
}

func MetricDashboard(c *gin.Context) {
	// 仪表盘：节点数、在线数、最近告警数、各节点最新指标
	nodeTotal, _ := storage.CountNodes()
	onlineTotal, _ := storage.CountOnlineNodes()
	since := time.Now().Add(-24 * time.Hour)
	alertCount, _ := storage.CountAlertsSince(since)
	latest, _ := storage.AllNodesLatest()

	c.JSON(http.StatusOK, gin.H{
		"code": 0,
		"data": gin.H{
			"node_total":   nodeTotal,
			"online_total": onlineTotal,
			"alert_24h":    alertCount,
			"metrics":      latest,
		},
	})
}
