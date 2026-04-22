package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

const (
	authUser     = "admin"
	authPassword = "admin123"
	authTokenVal = "cloud_monitor_session"
)

func AuthToken() string {
	return authTokenVal
}

type LoginReq struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
}

func AuthLogin(c *gin.Context) {
	var req LoginReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusOK, gin.H{"code": 400, "msg": "请填写用户名和密码"})
		return
	}
	if req.Username != authUser || req.Password != authPassword {
		c.JSON(http.StatusOK, gin.H{"code": 401, "msg": "用户名或密码错误"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 0, "data": gin.H{"token": authTokenVal}})
}
