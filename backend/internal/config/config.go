package config

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"gopkg.in/yaml.v3"
)

const (
	RuleTypeHostname = "hostname"
	RuleTypePrefix   = "prefix"
)

type AppConfig struct {
	Name string `json:"name" yaml:"name"`
}

type NotificationConfig struct {
	Lark LarkConfig `json:"lark" yaml:"lark"`
}

type LarkConfig struct {
	WebhookURL     string   `json:"webhook_url" yaml:"webhook_url"`
	Secret         string   `json:"secret" yaml:"secret"`
	Title          string   `json:"title" yaml:"title"`
	DashboardURL   string   `json:"dashboard_url" yaml:"dashboard_url"`
	MentionUserIDs []string `json:"mention_user_ids" yaml:"mention_user_ids"`
}

type Rule struct {
	Name      string   `json:"name" yaml:"name"`
	Label     string   `json:"label" yaml:"label"`
	Type      string   `json:"type" yaml:"type"`
	Hostnames []string `json:"hostnames" yaml:"hostnames"`
	Prefixes  []string `json:"prefixes" yaml:"prefixes"`
}

type Zone struct {
	Domain string `json:"domain" yaml:"domain"`
	ZoneID string `json:"zone_id" yaml:"zone_id"`
	Rules  []Rule `json:"rules" yaml:"rules"`
}

type FileConfig struct {
	App struct {
		Name string `json:"name" yaml:"name"`
	} `json:"app" yaml:"app"`
	Cloudflare struct {
		Zones []Zone `json:"zones" yaml:"zones"`
	} `json:"cloudflare" yaml:"cloudflare"`
	Notification NotificationConfig `json:"notification" yaml:"notification"`
}

type Config struct {
	AppEnv                 string
	AppPort                string
	JWTSecret              string
	AdminUsername          string
	AdminPassword          string
	SQLitePath             string
	ConfigFile             string
	MockCloudflare         bool
	MockCloudflareForceErr bool
	CloudflareAPIBaseURL   string
	CloudflareAPIToken     string
	CloudflareAccountID    string
	App                    AppConfig
	Zones                  []Zone
	Notification           NotificationConfig
	HTTPTimeout            time.Duration
}

func Load() (Config, error) {
	loadDotEnvCandidates(".env", "../.env")

	cfg := Config{
		AppEnv:                 getEnv("APP_ENV", "dev"),
		AppPort:                getEnv("APP_PORT", "8080"),
		JWTSecret:              getEnv("JWT_SECRET", "replace-me"),
		AdminUsername:          getEnv("ADMIN_USERNAME", "admin"),
		AdminPassword:          getEnv("ADMIN_PASSWORD", "admin123"),
		SQLitePath:             getEnv("SQLITE_PATH", "./data/app.db"),
		ConfigFile:             getEnv("CONFIG_FILE", "./backend/config.yaml"),
		MockCloudflare:         getEnvBool("MOCK_CLOUDFLARE", true),
		MockCloudflareForceErr: getEnvBool("MOCK_CLOUDFLARE_FORCE_ERROR", false),
		CloudflareAPIBaseURL:   getEnv("CLOUDFLARE_API_BASE_URL", "https://api.cloudflare.com/client/v4"),
		CloudflareAPIToken:     strings.TrimSpace(os.Getenv("CLOUDFLARE_API_TOKEN")),
		CloudflareAccountID:    strings.TrimSpace(os.Getenv("CLOUDFLARE_ACCOUNT_ID")),
		Notification: NotificationConfig{
			Lark: LarkConfig{
				Title: "Cloudflare Cache Purge Notification",
			},
		},
		HTTPTimeout: 15 * time.Second,
	}

	if err := loadFileConfig(&cfg); err != nil {
		return Config{}, err
	}
	if err := validate(cfg); err != nil {
		return Config{}, err
	}

	return cfg, nil
}

func loadFileConfig(cfg *Config) error {
	data, err := os.ReadFile(cfg.ConfigFile)
	if err != nil && !filepath.IsAbs(cfg.ConfigFile) {
		alt := filepath.Clean(filepath.Join("..", cfg.ConfigFile))
		data, err = os.ReadFile(alt)
		if err == nil {
			cfg.ConfigFile = alt
		}
	}
	if err != nil {
		return fmt.Errorf("读取 config 文件失败: %w", err)
	}

	var fileCfg FileConfig
	if err := yaml.Unmarshal(data, &fileCfg); err != nil {
		return fmt.Errorf("解析 config 文件失败: %w", err)
	}

	cfg.App = AppConfig{Name: fileCfg.App.Name}
	cfg.Zones = fileCfg.Cloudflare.Zones
	if fileCfg.Notification.Lark.WebhookURL != "" {
		cfg.Notification.Lark.WebhookURL = strings.TrimSpace(fileCfg.Notification.Lark.WebhookURL)
	}
	if fileCfg.Notification.Lark.Secret != "" {
		cfg.Notification.Lark.Secret = strings.TrimSpace(fileCfg.Notification.Lark.Secret)
	}
	if fileCfg.Notification.Lark.Title != "" {
		cfg.Notification.Lark.Title = strings.TrimSpace(fileCfg.Notification.Lark.Title)
	}
	if fileCfg.Notification.Lark.DashboardURL != "" {
		cfg.Notification.Lark.DashboardURL = strings.TrimSpace(fileCfg.Notification.Lark.DashboardURL)
	}
	if len(fileCfg.Notification.Lark.MentionUserIDs) > 0 {
		cfg.Notification.Lark.MentionUserIDs = normalizeList(fileCfg.Notification.Lark.MentionUserIDs)
	}
	applyNotificationEnvOverrides(cfg)
	return nil
}

func validate(cfg Config) error {
	if cfg.JWTSecret == "" {
		return errors.New("JWT_SECRET 不能为空")
	}
	if cfg.AdminUsername == "" || cfg.AdminPassword == "" {
		return errors.New("管理员账号密码不能为空")
	}
	for _, zone := range cfg.Zones {
		if zone.Domain == "" || zone.ZoneID == "" {
			return fmt.Errorf("zone 配置不完整: %+v", zone)
		}
		for _, rule := range zone.Rules {
			if rule.Name == "" || rule.Label == "" {
				return fmt.Errorf("规则配置不完整: %+v", rule)
			}
			switch rule.Type {
			case RuleTypeHostname:
				if len(rule.Hostnames) == 0 {
					return fmt.Errorf("hostname 规则必须配置 hostnames: %s", rule.Name)
				}
			case RuleTypePrefix:
				if len(rule.Prefixes) == 0 {
					return fmt.Errorf("prefix 规则必须配置 prefixes: %s", rule.Name)
				}
			default:
				return fmt.Errorf("不支持的规则类型: %s", rule.Type)
			}
		}
	}
	return nil
}

func loadDotEnvCandidates(paths ...string) {
	for _, path := range paths {
		loadDotEnv(path)
	}
}

func loadDotEnv(path string) {
	data, err := os.ReadFile(path)
	if err != nil {
		return
	}

	lines := strings.Split(string(data), "\n")
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		parts := strings.SplitN(line, "=", 2)
		if len(parts) != 2 {
			continue
		}
		key := strings.TrimSpace(parts[0])
		value := strings.Trim(strings.TrimSpace(parts[1]), `"'`)
		if key == "" {
			continue
		}
		if _, exists := os.LookupEnv(key); !exists {
			_ = os.Setenv(key, value)
		}
	}
}

func getEnv(key, fallback string) string {
	value := strings.TrimSpace(os.Getenv(key))
	if value == "" {
		return fallback
	}
	return value
}

func getEnvBool(key string, fallback bool) bool {
	value := strings.TrimSpace(os.Getenv(key))
	if value == "" {
		return fallback
	}
	parsed, err := strconv.ParseBool(value)
	if err != nil {
		return fallback
	}
	return parsed
}

func applyNotificationEnvOverrides(cfg *Config) {
	if value, ok := lookupTrimmedEnv("LARK_WEBHOOK_URL"); ok && value != "" {
		cfg.Notification.Lark.WebhookURL = value
	}
	if value, ok := lookupTrimmedEnv("LARK_SECRET"); ok && value != "" {
		cfg.Notification.Lark.Secret = value
	}
	if value, ok := lookupTrimmedEnv("LARK_TITLE"); ok && value != "" {
		cfg.Notification.Lark.Title = value
	}
	if value, ok := lookupTrimmedEnv("LARK_DASHBOARD_URL"); ok {
		cfg.Notification.Lark.DashboardURL = value
	}
	if value, ok := lookupTrimmedEnv("LARK_MENTION_USER_IDS"); ok {
		cfg.Notification.Lark.MentionUserIDs = splitCommaSeparated(value)
	}
}

func lookupTrimmedEnv(key string) (string, bool) {
	value, ok := os.LookupEnv(key)
	if !ok {
		return "", false
	}
	return strings.TrimSpace(value), true
}

func splitCommaSeparated(value string) []string {
	if value == "" {
		return nil
	}
	parts := strings.Split(value, ",")
	return normalizeList(parts)
}

func normalizeList(values []string) []string {
	items := make([]string, 0, len(values))
	for _, value := range values {
		trimmed := strings.TrimSpace(value)
		if trimmed == "" {
			continue
		}
		items = append(items, trimmed)
	}
	return items
}
