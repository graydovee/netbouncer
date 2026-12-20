package config

import (
	"fmt"
	"os"

	"gopkg.in/yaml.v3"
)

// LoadConfig 从文件加载配置
func LoadConfig(configPath string) (*Config, error) {
	if configPath == "" {
		return nil, fmt.Errorf("config path is empty")
	}

	data, err := os.ReadFile(configPath)
	if err != nil {
		return nil, fmt.Errorf("failed to read config file %s: %w", configPath, err)
	}

	cfg := DefaultConfig()
	if err := yaml.Unmarshal(data, cfg); err != nil {
		return nil, fmt.Errorf("failed to parse config file %s: %w", configPath, err)
	}

	return cfg, nil
}

// SaveConfig 保存配置到文件
func SaveConfig(cfg *Config, configPath string) error {
	data, err := yaml.Marshal(cfg)
	if err != nil {
		return fmt.Errorf("failed to marshal config: %w", err)
	}

	if err := os.WriteFile(configPath, data, 0644); err != nil {
		return fmt.Errorf("failed to write config file %s: %w", configPath, err)
	}

	return nil
}

// DefaultConfig 返回默认配置
func DefaultConfig() *Config {
	return &Config{
		History: HistoryConfig{BudgetBytes: 2 << 30, ReserveBytes: 2 << 30},
		Monitor: MonitorConfig{
			Interface:            "",
			ExcludeSubnets:       "",
			Window:               30,
			Timeout:              60 * 60 * 24, // 24小时
			HistoryInterval:      60,           // 60秒采样一次
			HistoryRetentionDays: 30,           // 1小时聚合层保留30天
			MaxTrackedIPs:        16384,        // 内存中最多追踪 16384 个远端 IP
			Snaplen:              128,          // 仅捕获包头（字节数取自 IP 头）
		},
		Policy: PolicyConfig{
			EvalInterval: 10,           // 10秒评估一次
			RiskWindow:   24 * 60 * 60, // 风险分窗口24小时
		},
		Firewall: FirewallConfig{
			Chain: "NETBOUNCER",
			IpSet: "netbouncer",
			Type:  "ipset",
		},
		Web: WebConfig{
			Listen: "0.0.0.0:8080",
		},
		Database: DatabaseConfig{
			Driver:   "sqlite",
			LogLevel: "warn",
			Host:     "",
			Port:     0,
			Username: "",
			Password: "",
			Database: "netbouncer.db",
			DSN:      "",
		},
	}
}
