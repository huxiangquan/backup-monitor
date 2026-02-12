package main

import (
	"encoding/json"
	"fmt"
	"os"
)

// Config 主配置结构
type Config struct {
	Schedule            string                `json:"schedule"`
	Notification        NotificationConfig    `json:"notification"`
	Log                 LogConfig             `json:"log"`
	MonitorDirectories  []MonitorDirectory    `json:"monitorDirectories"`
}

// NotificationConfig 通知配置
type NotificationConfig struct {
	Dingtalk DingtalkConfig `json:"dingtalk"`
	Wechat   WechatConfig   `json:"wechat"`
}

// DingtalkConfig 钉钉配置
type DingtalkConfig struct {
	Enabled bool   `json:"enabled"`
	Webhook string `json:"webhook"`
	Secret  string `json:"secret"`
	Keyword string `json:"keyword"`
}

// WechatConfig 微信配置
type WechatConfig struct {
	Enabled  bool   `json:"enabled"`
	CorpID   string `json:"corpId"`
	AgentID  int    `json:"agentId"`
	Secret   string `json:"secret"`
	ToUser   string `json:"toUser"`
}

// LogConfig 日志配置
type LogConfig struct {
	Enabled    bool   `json:"enabled"`
	Path       string `json:"path"`
	MaxSize    int    `json:"maxSize"`
	MaxBackups int    `json:"maxBackups"`
}

// MonitorDirectory 监控目录配置
type MonitorDirectory struct {
	Alias       string `json:"alias"`
	Path        string `json:"path"`
	MonitorType string `json:"monitorType"` // "date" 或 "filename"
	DaysRange   int    `json:"daysRange"`   // 0=当天, 1=昨天, ...
	MinFiles    int    `json:"minFiles"`    // 0=只要有符合条件文件就算成功
	Enabled     bool   `json:"enabled"`
}

// LoadConfig 加载配置文件
func LoadConfig(configPath string) (*Config, error) {
	data, err := os.ReadFile(configPath)
	if err != nil {
		return nil, fmt.Errorf("读取配置文件失败: %w", err)
	}

	var config Config
	if err := json.Unmarshal(data, &config); err != nil {
		return nil, fmt.Errorf("解析配置文件失败: %w", err)
	}

	// 验证配置
	if err := validateConfig(&config); err != nil {
		return nil, fmt.Errorf("配置验证失败: %w", err)
	}

	return &config, nil
}

// validateConfig 验证配置
func validateConfig(config *Config) error {
	// 验证监控目录
	if len(config.MonitorDirectories) == 0 {
		return fmt.Errorf("至少需要配置一个监控目录")
	}

	for i, dir := range config.MonitorDirectories {
		if dir.Alias == "" {
			return fmt.Errorf("监控目录[%d]别名不能为空", i)
		}
		if dir.Path == "" {
			return fmt.Errorf("监控目录[%s]路径不能为空", dir.Alias)
		}
		if dir.MonitorType != "date" && dir.MonitorType != "filename" {
			return fmt.Errorf("监控目录[%s]监控类型必须是 'date' 或 'filename'", dir.Alias)
		}
		if dir.DaysRange < 0 {
			return fmt.Errorf("监控目录[%s]天数范围不能为负数", dir.Alias)
		}
		if dir.MinFiles < 0 {
			return fmt.Errorf("监控目录[%s]最小文件数不能为负数", dir.Alias)
		}
	}

	// 验证通知配置
	if config.Notification.Dingtalk.Enabled {
		if config.Notification.Dingtalk.Webhook == "" {
			return fmt.Errorf("钉钉通知已启用但webhook为空")
		}
	}

	if config.Notification.Wechat.Enabled {
		if config.Notification.Wechat.CorpID == "" {
			return fmt.Errorf("微信通知已启用但corpId为空")
		}
		if config.Notification.Wechat.Secret == "" {
			return fmt.Errorf("微信通知已启用但secret为空")
		}
		if config.Notification.Wechat.AgentID == 0 {
			return fmt.Errorf("微信通知已启用但agentId为空")
		}
	}

	// 验证日志配置
	if config.Log.Enabled {
		if config.Log.Path == "" {
			return fmt.Errorf("日志记录已启用但路径为空")
		}
	}

	return nil
}
