package config

import (
	"fmt"
	"log"
	"os"
	"strings"

	"github.com/BurntSushi/toml"
	"github.com/joho/godotenv"
)

// OIDCApp 接入统一认证门户的业务系统定义
type OIDCApp struct {
	ID           string   `toml:"id" json:"id"`
	Name         string   `toml:"name" json:"name"`
	Description  string   `toml:"description" json:"description"`
	Icon         string   `toml:"icon" json:"icon"`
	EntryURL     string   `toml:"entry_url" json:"entry_url"`
	RedirectURIs []string `toml:"redirect_uris" json:"redirect_uris"`
	ClientSecret string   `toml:"client_secret" json:"-"` // 优先由环境变量 OIDC_SECRET_<ID> 覆盖
	RequiredRole string   `toml:"required_role" json:"required_role"`
}

type tomlFile struct {
	Server struct {
		Port            string `toml:"port"`
		HostIP          string `toml:"host_ip"`
		PublicIssuer    string `toml:"public_issuer"`
		CompanyName     string `toml:"company_name"`
		FakeEmailDomain string `toml:"fake_email_domain"`
		EnableWeChat    bool   `toml:"enable_wechat"`
	} `toml:"server"`
	Storage struct {
		DBPath     string `toml:"db_path"`
		RSAKeyPath string `toml:"rsa_key_path"`
	} `toml:"storage"`
	Apps []OIDCApp `toml:"apps"`
}

// AppConfig 全局配置结构体
type AppConfig struct {
	EnableWeChat    bool
	Port            string
	CompanyName     string
	JWTSecret       string
	AdminPassword   string
	FakeEmailDomain string
	HostIP          string
	PublicIssuer    string

	DBPath     string
	RSAKeyPath string
	Apps       []OIDCApp

	// 兼容旧代码或未启用模块的备用字段
	OpenWebUIURL     string
	WeChatCorpID     string
	WeChatAgentID    string
	WeChatCorpSecret string
}

var Global *AppConfig

func LoadConfig() *AppConfig {
	// 本地开发加载 .env；容器环境下文件不存在则自动跳过，直接读取 K8s 注入的环境变量
	_ = godotenv.Load()

	var fc tomlFile
	configPath := getEnv("CONFIG_PATH", "./config.toml")
	if _, err := toml.DecodeFile(configPath, &fc); err != nil {
		log.Fatalf("加载 TOML 配置文件 %s 失败: %v", configPath, err)
	}

	port := firstNonEmpty(os.Getenv("PORT"), fc.Server.Port, "3090")
	hostIP := firstNonEmpty(os.Getenv("HOST_IP"), fc.Server.HostIP, "192.168.17.220")
	publicIssuer := strings.TrimRight(firstNonEmpty(os.Getenv("PUBLIC_ISSUER"), fc.Server.PublicIssuer, fmt.Sprintf("http://%s:%s", hostIP, port)), "/")
	companyName := firstNonEmpty(os.Getenv("COMPANY_NAME"), fc.Server.CompanyName, "企业 AI 统一认证平台")
	fakeEmailDomain := firstNonEmpty(os.Getenv("FAKE_EMAIL_DOMAIN"), fc.Server.FakeEmailDomain, "company.com")

	dbPath := firstNonEmpty(os.Getenv("DB_PATH"), fc.Storage.DBPath, "./oidc.db")
	rsaKeyPath := firstNonEmpty(os.Getenv("OIDC_RSA_KEY_PATH"), fc.Storage.RSAKeyPath, "./oidc_rsa.pem")

	enableWeChat := fc.Server.EnableWeChat
	if envWC := os.Getenv("ENABLE_WECHAT"); envWC != "" {
		enableWeChat = (envWC == "true" || envWC == "1")
	}

	// 为每个应用绑定密钥：优先读环境变量 OIDC_SECRET_<大写ID>（如 OIDC_SECRET_WEKNORA）
	var openWebUIURL string
	for i := range fc.Apps {
		envKey := "OIDC_SECRET_" + strings.ToUpper(strings.ReplaceAll(fc.Apps[i].ID, "-", "_"))
		if sec := os.Getenv(envKey); sec != "" {
			fc.Apps[i].ClientSecret = sec
		}
		if fc.Apps[i].ID == "openwebui" && openWebUIURL == "" {
			openWebUIURL = strings.TrimSuffix(fc.Apps[i].EntryURL, "/oauth/oidc/login")
		}
	}

	Global = &AppConfig{
		EnableWeChat:    enableWeChat,
		Port:            port,
		CompanyName:     companyName,
		JWTSecret:       getEnv("JWT_SECRET", "default_secret_key_change_me"),
		AdminPassword:   getEnv("ADMIN_PASSWORD", "admin123"),
		FakeEmailDomain: fakeEmailDomain,
		HostIP:          hostIP,
		PublicIssuer:    publicIssuer,

		DBPath:     dbPath,
		RSAKeyPath: rsaKeyPath,
		Apps:       fc.Apps,

		OpenWebUIURL:     firstNonEmpty(os.Getenv("OPENWEBUI_URL"), openWebUIURL, fmt.Sprintf("http://%s:3080", hostIP)),
		WeChatCorpID:     getEnv("WECHAT_CORPID", ""),
		WeChatAgentID:    getEnv("WECHAT_AGENTID", ""),
		WeChatCorpSecret: getEnv("WECHAT_CORPSECRET", ""),
	}

	return Global
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

func firstNonEmpty(vals ...string) string {
	for _, v := range vals {
		if strings.TrimSpace(v) != "" {
			return strings.TrimSpace(v)
		}
	}
	return ""
}
