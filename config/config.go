// internal/config/config.go
package config

import (
	"os"

	"github.com/joho/godotenv"
)

// AppConfig 全局配置结构体
type AppConfig struct {
	EnableWeChat    bool
	Port            string
	CompanyName     string
	JWTSecret       string
	OpenWebUIURL    string
	AdminPassword   string
	FakeEmailDomain string
	HostIP          string

	WeChatCorpID     string
	WeChatAgentID    string
	WeChatCorpSecret string
}

// Global 导出给全局使用的配置对象
var Global *AppConfig

// LoadConfig 加载 .env 配置文件
func LoadConfig() *AppConfig {
	// 尝试加载 .env 文件，如果不存在则忽略（降级使用环境变量或默认值）
	_ = godotenv.Load()

	Global = &AppConfig{
		EnableWeChat:    getEnvBool("ENABLE_WECHAT", false),
		Port:            getEnv("PORT", "3090"),
		CompanyName:     getEnv("COMPANY_NAME", "企业工号单点登录网关"),
		JWTSecret:       getEnv("JWT_SECRET", "default_secret_key_2026"),
		OpenWebUIURL:    getEnv("OPENWEBUI_URL", "http://localhost:3080"),
		AdminPassword:   getEnv("ADMIN_PASSWORD", "admin123"),
		FakeEmailDomain: getEnv("FAKE_EMAIL_DOMAIN", "company.com"),
		HostIP:          getEnv("HOST_IP", "192.168.17.220"),

		WeChatCorpID:     getEnv("WECHAT_CORPID", ""),
		WeChatAgentID:    getEnv("WECHAT_AGENTID", ""),
		WeChatCorpSecret: getEnv("WECHAT_CORPSECRET", ""),
	}

	return Global
}

// 辅助函数：获取环境变量，若为空则返回默认备用值
func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

func getEnvBool(key string, fallback bool) bool {
	value := os.Getenv(key)
	if value == "" {
		return fallback
	}
	return value == "true" || value == "1"
}
