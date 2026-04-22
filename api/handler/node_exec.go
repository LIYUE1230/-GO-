package handler

import (
	"cloud-monitor/internal/node"
	"cloud-monitor/internal/storage"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

// NodeExecReq 远程执行请求
type NodeExecReq struct {
	WorkDir string `json:"work_dir"` // 工作目录，可选
	Script  string `json:"script"`   // 脚本内容（bash）
}

func NodeExec(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "msg": "invalid id"})
		return
	}
	n, err := storage.GetNodeByID(uint(id))
	if err != nil || n == nil {
		c.JSON(http.StatusNotFound, gin.H{"code": 404, "msg": "node not found"})
		return
	}

	var req NodeExecReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "msg": "缺少 script 参数"})
		return
	}

	client, err := node.NewClient(n.IP, n.SSHPort, n.Username, n.Password)
	if err != nil {
		c.JSON(http.StatusOK, gin.H{"code": 500, "msg": "SSH 连接失败: " + err.Error()})
		return
	}

	output, execErr := client.RunScript(req.WorkDir, req.Script)
	if execErr != nil {
		c.JSON(http.StatusOK, gin.H{
			"code":   0,
			"data":  gin.H{"output": output, "ok": false, "error": execErr.Error()},
		})
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"code": 0,
		"data": gin.H{"output": output, "ok": true},
	})
}
