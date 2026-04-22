package handler

import (
	"cloud-monitor/internal/storage"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
)

func AlertList(c *gin.Context) {
	limit := 100
	if l := c.Query("limit"); l != "" {
		if n, e := strconv.Atoi(l); e == nil && n > 0 {
			limit = n
		}
	}
	level := c.Query("level")
	var startTime, endTime *time.Time
	if s := c.Query("start_time"); s != "" {
		if t, e := time.Parse(time.RFC3339, s); e == nil {
			startTime = &t
		}
	}
	if s := c.Query("end_time"); s != "" {
		if t, e := time.Parse(time.RFC3339, s); e == nil {
			endTime = &t
		}
	}
	list, err := storage.ListAlertsWithNodeFilter(limit, level, startTime, endTime)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "msg": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 0, "data": list})
}

func AlertStats(c *gin.Context) {
	warning, _ := storage.CountAlertsByLevel(storage.AlertLevelWarning)
	critical, _ := storage.CountAlertsByLevel(storage.AlertLevelCritical)
	c.JSON(http.StatusOK, gin.H{
		"code": 0,
		"data": gin.H{
			"warning":  warning,
			"critical": critical,
		},
	})
}
