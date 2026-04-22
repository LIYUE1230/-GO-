package handler

import (
	"cloud-monitor/internal/storage"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

func NodeList(c *gin.Context) {
	list, err := storage.ListNodes()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "msg": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 0, "data": list})
}

func NodeGet(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "msg": "invalid id"})
		return
	}
	n, err := storage.GetNodeByID(uint(id))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"code": 404, "msg": "node not found"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 0, "data": n})
}

type NodeAddReq struct {
	Hostname string `json:"hostname" binding:"required"`
	IP       string `json:"ip" binding:"required"`
	SSHPort  int    `json:"ssh_port"`
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
}

func NodeAdd(c *gin.Context) {
	var req NodeAddReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "msg": err.Error()})
		return
	}
	if req.SSHPort <= 0 {
		req.SSHPort = 22
	}
	n := &storage.Node{
		Hostname: req.Hostname,
		IP:      req.IP,
		SSHPort: req.SSHPort,
		Username: req.Username,
		Password: req.Password,
		Status:   storage.NodeStatusOffline,
	}
	if err := storage.CreateNode(n); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "msg": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 0, "data": n})
}

func NodeDelete(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "msg": "invalid id"})
		return
	}
	if err := storage.DeleteNode(uint(id)); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "msg": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 0})
}
