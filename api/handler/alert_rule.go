package handler

import (
	"cloud-monitor/internal/storage"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

func AlertRuleList(c *gin.Context) {
	list, err := storage.ListAlertRules()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "msg": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 0, "data": list})
}

type AlertRuleAddReq struct {
	Name       string  `json:"name" binding:"required"`
	MetricType string  `json:"metric_type" binding:"required"` // cpu / memory / disk
	Operator   string  `json:"operator" binding:"required"`    // gt / lt
	Threshold  float64 `json:"threshold" binding:"required"`
	AlertLevel string  `json:"alert_level"`                   // warning / critical
	MessageTpl string  `json:"message_tpl"`
	Enabled    bool   `json:"enabled"`
}

func AlertRuleAdd(c *gin.Context) {
	var req AlertRuleAddReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "msg": err.Error()})
		return
	}
	if req.MetricType != storage.AlertTypeCPU && req.MetricType != storage.AlertTypeMemory && req.MetricType != storage.AlertTypeDisk {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "msg": "metric_type 须为 cpu / memory / disk"})
		return
	}
	if req.Operator != "gt" && req.Operator != "lt" {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "msg": "operator 须为 gt / lt"})
		return
	}
	if req.AlertLevel == "" {
		req.AlertLevel = storage.AlertLevelWarning
	}
	r := &storage.AlertRule{
		Name:       req.Name,
		MetricType: req.MetricType,
		Operator:   req.Operator,
		Threshold:  req.Threshold,
		AlertLevel: req.AlertLevel,
		MessageTpl: req.MessageTpl,
		Enabled:    req.Enabled,
	}
	if err := storage.CreateAlertRule(r); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "msg": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 0, "data": r})
}

func AlertRuleUpdate(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "msg": "invalid id"})
		return
	}
	r, err := storage.GetAlertRuleByID(uint(id))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"code": 404, "msg": "规则不存在"})
		return
	}
	var req struct {
		Name       *string  `json:"name"`
		MetricType *string  `json:"metric_type"`
		Operator   *string  `json:"operator"`
		Threshold  *float64 `json:"threshold"`
		AlertLevel *string  `json:"alert_level"`
		MessageTpl *string  `json:"message_tpl"`
		Enabled    *bool    `json:"enabled"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "msg": err.Error()})
		return
	}
	if req.Name != nil {
		r.Name = *req.Name
	}
	if req.MetricType != nil {
		r.MetricType = *req.MetricType
	}
	if req.Operator != nil {
		r.Operator = *req.Operator
	}
	if req.Threshold != nil {
		r.Threshold = *req.Threshold
	}
	if req.AlertLevel != nil {
		r.AlertLevel = *req.AlertLevel
	}
	if req.MessageTpl != nil {
		r.MessageTpl = *req.MessageTpl
	}
	if req.Enabled != nil {
		r.Enabled = *req.Enabled
	}
	if err := storage.UpdateAlertRule(r); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "msg": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 0, "data": r})
}

func AlertRuleDelete(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "msg": "invalid id"})
		return
	}
	if err := storage.DeleteAlertRule(uint(id)); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "msg": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 0})
}
