package config

// Config 主配置结构
type Config struct {
	History  HistoryConfig     `yaml:"history"`
	Monitor  MonitorConfig     `yaml:"monitor"`
	Firewall FirewallConfig    `yaml:"firewall"`
	Policy   PolicyConfig      `yaml:"policy"`
	Web      WebConfig         `yaml:"web"`
	Database DatabaseConfig    `yaml:"database"`
	Rules    []RulesInitConfig `yaml:"rules"` // 初始化的默认规则
}

// MonitorConfig 网络和监控配置
type MonitorConfig struct {
	Interface      string `yaml:"interface"`       // 网络接口名称
	ExcludeSubnets string `yaml:"exclude_subnets"` // 排除的子网（逗号分隔）
	Window         int    `yaml:"window"`          // 监控时间窗口（秒）
	Timeout        int    `yaml:"timeout"`         // 连接超时时间（秒）
	CaptureFilter  string `yaml:"capture_filter"`  // BPF 捕获过滤器，留空使用默认 "tcp or udp or icmp or icmp6"

	// 流量历史持久化
	HistoryInterval      int `yaml:"history_interval"`       // 采样间隔（秒），0 表示禁用历史持久化
	HistoryRetentionDays int `yaml:"history_retention_days"` // 固定30天，容量不足时自动缩短
	MaxTrackedIPs        int `yaml:"max_tracked_ips"`        // 内存中追踪的最大远端 IP 数，0 表示不限制，默认 16384
	Snaplen              int `yaml:"snaplen"`                // pcap 抓包长度（字节），0 表示使用默认 128
}

// PolicyConfig 策略引擎配置
type PolicyConfig struct {
	EvalInterval int `yaml:"eval_interval"` // 策略评估间隔（秒），0 表示禁用策略引擎
	RiskWindow   int `yaml:"risk_window"`   // 风险分统计窗口（秒），窗口外的事件不再计入
}

type FirewallType string

const (
	FirewallTypeIptables FirewallType = "iptables"
	FirewallTypeIpSet    FirewallType = "ipset"
	FirewallTypeMock     FirewallType = "mock"
)

// FirewallConfig 防火墙配置
type FirewallConfig struct {
	Chain string `yaml:"chain"` // iptables链名称
	IpSet string `yaml:"ipset"` // ipset名称，如果设置则使用ipset
	Type  string `yaml:"type"`  // 防火墙类型，"iptables" 或 "ipset" 或 "mock"
}

type RulesInitConfig struct {
	Group            string   `yaml:"group"`
	GroupDescription string   `yaml:"groupDescription"`
	Action           string   `yaml:"action"`
	Override         bool     `yaml:"override"`
	IpNets           []string `yaml:"ipNets"`
}

// WebConfig Web服务配置
type WebConfig struct {
	Listen string     `yaml:"listen"` // Web服务监听地址
	Auth   AuthConfig `yaml:"auth"`   // 认证配置
}

// AuthConfig 认证配置
type AuthConfig struct {
	Enabled bool            `yaml:"enabled"` // 是否启用认证
	Type    string          `yaml:"type"`    // 认证类型: "basic" 或 "oidc"
	Basic   BasicAuthConfig `yaml:"basic"`   // BasicAuth配置
	OIDC    OIDCConfig      `yaml:"oidc"`    // OIDC配置
}

// BasicAuthConfig BasicAuth认证配置
type BasicAuthConfig struct {
	Username string `yaml:"username"` // 用户名
	Password string `yaml:"password"` // 密码
}

// OIDCConfig OIDC认证配置
type OIDCConfig struct {
	ClientID      string `yaml:"client_id"`      // OIDC客户端ID
	ClientSecret  string `yaml:"client_secret"`  // OIDC客户端密钥
	IssuerURL     string `yaml:"issuer_url"`     // OIDC提供者URL (如: https://accounts.google.com)
	RedirectURL   string `yaml:"redirect_url"`   // 重定向URL (如: http://localhost:8080/auth/callback)
	SessionSecret string `yaml:"session_secret"` // Session签名密钥
}

// DatabaseConfig 数据库配置
type DatabaseConfig struct {
	Driver   string `yaml:"driver"`    // "sqlite", "mysql", "postgres" 等
	Host     string `yaml:"host"`      // 数据库主机地址
	Port     int    `yaml:"port"`      // 数据库端口号
	Username string `yaml:"username"`  // 数据库用户名
	Password string `yaml:"password"`  // 数据库密码
	Database string `yaml:"database"`  // 数据库名称或文件路径
	DSN      string `yaml:"dsn"`       // 数据库连接字符串
	LogLevel string `yaml:"log_level"` // SQL日志级别: "silent", "error", "warn", "info"
}

// HistoryConfig controls the independent versioned shard directory. Retention is fixed at 6h/7d/30d.
type HistoryConfig struct {
	Directory    string `yaml:"directory"`
	BudgetBytes  int64  `yaml:"budget_bytes"`
	ReserveBytes uint64 `yaml:"reserve_bytes"`
}
