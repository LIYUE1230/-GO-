package config

import (
	"os"

	"gopkg.in/yaml.v3"
)

type Server struct {
	Port int    `yaml:"port"`
	Mode string `yaml:"mode"`
}

type Database struct {
	Driver   string `yaml:"driver"`   // mysql
	Host     string `yaml:"host"`     // 127.0.0.1
	Port     int    `yaml:"port"`     // 3306
	User     string `yaml:"user"`     // root
	Password string `yaml:"password"` // your password
	Name     string `yaml:"name"`     // database name
}

type Collector struct {
	IntervalSec int `yaml:"interval_sec"`
	RetryTimes  int `yaml:"retry_times"`
}

type Analyzer struct {
	CPUThreshold    int `yaml:"cpu_threshold"`
	MemoryThreshold int `yaml:"memory_threshold"`
	DiskThreshold   int `yaml:"disk_threshold"`
}

type Config struct {
	Server   Server   `yaml:"server"`
	Database Database `yaml:"database"`
	Collector Collector `yaml:"collector"`
	Analyzer  Analyzer  `yaml:"analyzer"`
}

var Cfg Config

func Load(path string) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	return yaml.Unmarshal(data, &Cfg)
}

func Init() {
	if Cfg.Server.Port == 0 {
		Cfg.Server.Port = 8080
	}
	if Cfg.Server.Mode == "" {
		Cfg.Server.Mode = "release"
	}
	// 数据库默认使用本地 MySQL，避免未配置时连接失败
	if Cfg.Database.Driver == "" {
		Cfg.Database.Driver = "mysql"
	}
	if Cfg.Database.Host == "" {
		Cfg.Database.Host = "127.0.0.1"
	}
	if Cfg.Database.Port == 0 {
		Cfg.Database.Port = 3306
	}
	if Cfg.Database.User == "" {
		Cfg.Database.User = "root"
	}
	if Cfg.Database.Name == "" {
		Cfg.Database.Name = "cloud_monitor"
	}
	if Cfg.Collector.IntervalSec == 0 {
		Cfg.Collector.IntervalSec = 5
	}
	if Cfg.Collector.RetryTimes == 0 {
		Cfg.Collector.RetryTimes = 3
	}
	if Cfg.Analyzer.CPUThreshold == 0 {
		Cfg.Analyzer.CPUThreshold = 90
	}
	if Cfg.Analyzer.MemoryThreshold == 0 {
		Cfg.Analyzer.MemoryThreshold = 90
	}
	if Cfg.Analyzer.DiskThreshold == 0 {
		Cfg.Analyzer.DiskThreshold = 10
	}
}
