package handler

import (
	"cloud-monitor/internal/storage"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

func WebhookList(c *gin.Context) {
	list, err := storage.ListWebhookConfigs()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "msg": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 0, "data": list})
}

type WebhookAddReq struct {
	Name     string `json:"name" binding:"required"`
	URL      string `json:"url" binding:"required"`
	Template string `json:"template"`
	Enabled  bool   `json:"enabled"`
}

func WebhookAdd(c *gin.Context) {
	var req WebhookAddReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "msg": err.Error()})
		return
	}
	w := &storage.WebhookConfig{
		Name:     req.Name,
		URL:      req.URL,
		Template: req.Template,
		Enabled:  req.Enabled,
	}
	if err := storage.CreateWebhookConfig(w); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "msg": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 0, "data": w})
}

func WebhookUpdate(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "msg": "invalid id"})
		return
	}
	w, err := storage.GetWebhookConfigByID(uint(id))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"code": 404, "msg": "不存在"})
		return
	}
	var req struct {
		Name     *string `json:"name"`
		URL      *string `json:"url"`
		Template *string `json:"template"`
		Enabled  *bool   `json:"enabled"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "msg": err.Error()})
		return
	}
	if req.Name != nil {
		w.Name = *req.Name
	}
	if req.URL != nil {
		w.URL = *req.URL
	}
	if req.Template != nil {
		w.Template = *req.Template
	}
	if req.Enabled != nil {
		w.Enabled = *req.Enabled
	}
	if err := storage.UpdateWebhookConfig(w); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "msg": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 0, "data": w})
}

func WebhookDelete(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "msg": "invalid id"})
		return
	}
	if err := storage.DeleteWebhookConfig(uint(id)); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "msg": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 0})
}
