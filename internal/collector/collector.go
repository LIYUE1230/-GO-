package collector

import (
	"cloud-monitor/internal/node"
	"cloud-monitor/internal/storage"
	"cloud-monitor/pkg/config"
	"cloud-monitor/pkg/logger"
	"context"
	"strconv"
	"strings"
	"sync"
	"time"
)

// MetricSnapshot 单次采集结果
type MetricSnapshot struct {
	NodeID       uint
	CPUUsage     float64
	MemoryUsage  float64
	DiskUsage    float64
	NetworkIn    uint64
	NetworkOut   uint64
	CollectTime  time.Time
	Err          error
}

type Collector struct {
	interval time.Duration
	retry    int
	onMetric func(MetricSnapshot)
	stop     context.CancelFunc
	wg       sync.WaitGroup
}

func New(onMetric func(MetricSnapshot)) *Collector {
	interval := time.Duration(config.Cfg.Collector.IntervalSec) * time.Second
	retry := config.Cfg.Collector.RetryTimes
	if retry <= 0 {
		retry = 3
	}
	return &Collector{
		interval: interval,
		retry:    retry,
		onMetric: onMetric,
	}
}

func (c *Collector) Start(ctx context.Context) {
	ctx, c.stop = context.WithCancel(ctx)
	ticker := time.NewTicker(c.interval)
	defer ticker.Stop()

	c.wg.Add(1)
	go func() {
		defer c.wg.Done()
		// 启动后先跑一轮
		c.collectOnce(ctx)
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				c.collectOnce(ctx)
			}
		}
	}()
}

func (c *Collector) Stop() {
	if c.stop != nil {
		c.stop()
	}
	c.wg.Wait()
}

func (c *Collector) collectOnce(ctx context.Context) {
	nodes, err := storage.NodesForCollect()
	if err != nil {
		logger.Error.Println("list nodes for collect:", err)
		return
	}
	if len(nodes) == 0 {
		return
	}

	var wg sync.WaitGroup
	for i := range nodes {
		n := &nodes[i]
		wg.Add(1)
		go func(n *storage.Node) {
			defer wg.Done()
			snap := c.collectNode(ctx, n)
			if c.onMetric != nil {
				c.onMetric(snap)
			}
		}(n)
	}
	wg.Wait()
}

func (c *Collector) collectNode(ctx context.Context, n *storage.Node) MetricSnapshot {
	snap := MetricSnapshot{NodeID: n.ID, CollectTime: time.Now()}

	client, err := node.NewClient(n.IP, n.SSHPort, n.Username, n.Password)
	if err != nil {
		snap.Err = err
		return snap
	}

	// 并发执行多条命令，减少 RTT
	var cpuOut, memOut, diskOut, netOut string
	var errCpu, errMem, errDisk, errNet error
	var wg sync.WaitGroup
	wg.Add(4)
	go func() { defer wg.Done(); cpuOut, errCpu = runWithRetry(client, c.retry, "cat /proc/stat") }()
	go func() { defer wg.Done(); memOut, errMem = runWithRetry(client, c.retry, "free -m") }()
	go func() { defer wg.Done(); diskOut, errDisk = runWithRetry(client, c.retry, "df -h /") }()
	go func() { defer wg.Done(); netOut, errNet = runWithRetry(client, c.retry, "cat /proc/net/dev") }()
	wg.Wait()

	if errCpu != nil {
		snap.Err = errCpu
		return snap
	}
	snap.CPUUsage = parseCPU(cpuOut)

	if errMem != nil {
		snap.Err = errMem
		return snap
	}
	snap.MemoryUsage = parseMemory(memOut)

	if errDisk != nil {
		snap.Err = errDisk
		return snap
	}
	snap.DiskUsage = parseDisk(diskOut)

	if errNet == nil {
		snap.NetworkIn, snap.NetworkOut = parseNetwork(netOut)
	}

	return snap
}

func runWithRetry(client *node.Client, retry int, cmd string) (string, error) {
	var lastErr error
	for i := 0; i < retry; i++ {
		out, err := client.Run(cmd)
		if err == nil {
			return out, nil
		}
		lastErr = err
		time.Sleep(time.Second)
	}
	return "", lastErr
}

// parseCPU 从 /proc/stat 第一行解析，计算瞬时使用率需两次采样，这里用简单估算
func parseCPU(raw string) float64 {
	lines := strings.SplitN(raw, "\n", 2)
	if len(lines) == 0 {
		return 0
	}
	fields := strings.Fields(lines[0])
	if len(fields) < 8 {
		return 0
	}
	// cpu user nice system idle iowait irq softirq
	var total, idle uint64
	for i := 1; i < len(fields); i++ {
		v, _ := strconv.ParseUint(fields[i], 10, 64)
		total += v
		if i == 4 {
			idle = v
		}
	}
	if total == 0 {
		return 0
	}
	return (1 - float64(idle)/float64(total)) * 100
}

func parseMemory(raw string) float64 {
	// free -m 输出: Mem: total used free shared buff/cache available
	lines := strings.Split(raw, "\n")
	for _, line := range lines {
		if !strings.HasPrefix(line, "Mem:") {
			continue
		}
		fields := strings.Fields(line)
		if len(fields) < 3 {
			return 0
		}
		total, _ := strconv.ParseFloat(fields[1], 64)
		used, _ := strconv.ParseFloat(fields[2], 64)
		if total <= 0 {
			return 0
		}
		return (used / total) * 100
	}
	return 0
}

func parseDisk(raw string) float64 {
	// df -h / 最后一行是根分区
	lines := strings.Split(strings.TrimSpace(raw), "\n")
	if len(lines) < 2 {
		return 0
	}
	last := lines[len(lines)-1]
	fields := strings.Fields(last)
	if len(fields) < 5 {
		return 0
	}
	// Use% 可能是最后一列
	for i := len(fields) - 1; i >= 0; i-- {
		s := strings.TrimSuffix(fields[i], "%")
		v, err := strconv.ParseFloat(s, 64)
		if err == nil && v >= 0 && v <= 100 {
			return v
		}
	}
	return 0
}

func parseNetwork(raw string) (in, out uint64) {
	lines := strings.Split(raw, "\n")
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "Inter-face") || strings.HasPrefix(line, "face") {
			continue
		}
		fields := strings.Fields(line)
		if len(fields) < 10 {
			continue
		}
		// 第一列是接口名带冒号
		if strings.HasPrefix(fields[0], "lo:") {
			continue
		}
		// 第二列 rx bytes, 第十列 tx bytes
		rx, _ := strconv.ParseUint(fields[1], 10, 64)
		tx, _ := strconv.ParseUint(fields[9], 10, 64)
		in += rx
		out += tx
	}
	return in, out
}
