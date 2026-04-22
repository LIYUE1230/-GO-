package node

import (
	"bytes"
	"encoding/base64"
	"fmt"
	"net"
	"strings"
	"time"

	"golang.org/x/crypto/ssh"
)

// Client 封装单次 SSH 会话执行命令
type Client struct {
	config *ssh.ClientConfig
	addr   string
}

// NewClient 根据节点信息创建 SSH 客户端
func NewClient(host string, port int, user, password string) (*Client, error) {
	config := &ssh.ClientConfig{
		User: user,
		Auth: []ssh.AuthMethod{
			ssh.Password(password),
		},
		HostKeyCallback: ssh.InsecureIgnoreHostKey(),
		Timeout:         10 * time.Second,
	}
	addr := fmt.Sprintf("%s:%d", host, port)
	return &Client{config: config, addr: addr}, nil
}

// Run 执行一条命令，返回标准输出
func (c *Client) Run(cmd string) (string, error) {
	out, _, err := c.RunWithOutput(cmd)
	return out, err
}

// RunWithOutput 执行命令，返回 stdout、stderr 和错误
func (c *Client) RunWithOutput(cmd string) (stdout, stderr string, err error) {
	conn, e := ssh.Dial("tcp", c.addr, c.config)
	if e != nil {
		return "", "", e
	}
	defer conn.Close()

	session, e := conn.NewSession()
	if e != nil {
		return "", "", e
	}
	defer session.Close()

	var outBuf, errBuf bytes.Buffer
	session.Stdout = &outBuf
	session.Stderr = &errBuf
	err = session.Run(cmd)
	return outBuf.String(), errBuf.String(), err
}

// RunScript 在可选工作目录下执行脚本内容（bash），返回合并后的输出
func (c *Client) RunScript(workDir, script string) (output string, err error) {
	if strings.TrimSpace(script) == "" {
		return "", fmt.Errorf("script is empty")
	}
	scriptB64 := base64.StdEncoding.EncodeToString([]byte(script))
	cmd := "echo '" + scriptB64 + "' | base64 -d | bash -s 2>&1"
	if workDir != "" {
		escaped := "'" + strings.ReplaceAll(workDir, "'", "'\"'\"'") + "'"
		cmd = "cd " + escaped + " && " + cmd
	}
	stdout, stderr, err := c.RunWithOutput(cmd)
	out := stdout
	if stderr != "" {
		if out != "" {
			out += "\n"
		}
		out += stderr
	}
	return out, err
}

// Ping 仅建立连接判断节点是否可达
func Ping(host string, port int, timeout time.Duration) bool {
	addr := fmt.Sprintf("%s:%d", host, port)
	conn, err := net.DialTimeout("tcp", addr, timeout)
	if err != nil {
		return false
	}
	conn.Close()
	return true
}
