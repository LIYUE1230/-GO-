package handler

import (
	"cloud-monitor/internal/node"
	"cloud-monitor/internal/storage"
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
)

// NodeInfo 通过 SSH 获取主机基础信息
type NodeInfo struct {
	OS        string `json:"os"`
	Kernel    string `json:"kernel"`
	CPUCores  int    `json:"cpu_cores"`
	MemTotal  int64  `json:"mem_total_mb"`
	Uptime    string `json:"uptime"`
}

func NodeProbe(c *gin.Context) {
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

	client, err := node.NewClient(n.IP, n.SSHPort, n.Username, n.Password)
	if err != nil {
		c.JSON(http.StatusOK, gin.H{"code": 500, "msg": "SSH 连接失败: " + err.Error()})
		return
	}

	info := NodeInfo{}

	if out, err := client.Run("uname -a"); err == nil {
		info.Kernel = strings.TrimSpace(out)
		if len(info.Kernel) > 80 {
			info.Kernel = info.Kernel[:80] + "..."
		}
	}

	if out, err := client.Run("cat /etc/os-release 2>/dev/null || cat /etc/redhat-release 2>/dev/null || echo ''"); err == nil {
		lines := strings.Split(strings.TrimSpace(out), "\n")
		for _, line := range lines {
			if strings.HasPrefix(line, "PRETTY_NAME=") {
				s := strings.TrimPrefix(line, "PRETTY_NAME=")
				info.OS = strings.Trim(s, `"`)
				break
			}
			if info.OS == "" && line != "" && !strings.Contains(line, "=") {
				info.OS = strings.TrimSpace(line)
			}
		}
	}

	if out, err := client.Run("nproc 2>/dev/null || echo 0"); err == nil {
		if v, e := strconv.ParseInt(strings.TrimSpace(out), 10, 64); e == nil {
			info.CPUCores = int(v)
		}
	}

	if out, err := client.Run("free -m 2>/dev/null | head -2"); err == nil {
		lines := strings.Split(out, "\n")
		for _, line := range lines {
			if strings.HasPrefix(line, "Mem:") {
				fields := strings.Fields(line)
				if len(fields) >= 2 {
					if v, e := strconv.ParseInt(fields[1], 10, 64); e == nil {
						info.MemTotal = v
					}
				}
				break
			}
		}
	}

	if out, err := client.Run("uptime -p 2>/dev/null || cat /proc/uptime | awk '{print int($1/3600)\"h\"}'"); err == nil {
		info.Uptime = strings.TrimSpace(out)
		if info.Uptime == "" {
			info.Uptime = "-"
		}
	}

	c.JSON(http.StatusOK, gin.H{"code": 0, "data": info})
}
