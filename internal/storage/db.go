package storage

import (
	"cloud-monitor/pkg/config"
	"cloud-monitor/pkg/logger"

	"fmt"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

var DB *gorm.DB

func Init() error {
	var err error
	d := config.Cfg.Database
	if d.Driver != "mysql" {
		d.Driver = "mysql"
	}
	dsn := fmt.Sprintf("%s:%s@tcp(%s:%d)/%s?charset=utf8mb4&parseTime=True&loc=Local",
		d.User, d.Password, d.Host, d.Port, d.Name)
	DB, err = gorm.Open(mysql.Open(dsn), &gorm.Config{})
	if err != nil {
		return err
	}
	if err = DB.AutoMigrate(&Node{}, &Metric{}, &Alert{}, &AlertRule{}, &WebhookConfig{}); err != nil {
		return err
	}
	logger.Info.Println("database initialized: mysql", d.Host, d.Port, d.Name)
	return nil
}
