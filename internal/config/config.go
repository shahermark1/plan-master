package config

import (
	"os"
	"strconv"
	"strings"
	"time"
)

// Config 全部来自环境变量，便于容器化部署。
type Config struct {
	Addr          string
	DataDir       string
	DBDSN         string
	SessionTTL    time.Duration
	SeedDemo      bool
	AdminPassword string // 非空时启动即重置 admin 密码（运维救急）

	OAMode     string // internal | http
	OAEndpoint string
	OAToken    string

	SSOMode         string // off | oauth2 | cas
	SSOAuthorizeURL string
	SSOTokenURL     string
	SSOUserInfoURL  string
	SSOClientID     string
	SSOClientSecret string
	SSORedirectURL  string
}

func Load() Config {
	c := Config{
		Addr:          ":" + getenv("PORT", "8080"),
		DataDir:       getenv("PLAN_DATA_DIR", "data"),
		SessionTTL:    time.Duration(getenvInt("SESSION_TTL_HOURS", 12)) * time.Hour,
		SeedDemo:      getenv("SEED_DEMO", "1") != "0",
		AdminPassword: getenv("PLAN_ADMIN_PASSWORD", ""),

		OAMode:     strings.ToLower(getenv("OA_MODE", "internal")),
		OAEndpoint: getenv("OA_ENDPOINT", ""),
		OAToken:    getenv("OA_TOKEN", ""),

		SSOMode:         strings.ToLower(getenv("SSO_MODE", "off")),
		SSOAuthorizeURL: getenv("SSO_AUTHORIZE_URL", ""),
		SSOTokenURL:     getenv("SSO_TOKEN_URL", ""),
		SSOUserInfoURL:  getenv("SSO_USERINFO_URL", ""),
		SSOClientID:     getenv("SSO_CLIENT_ID", ""),
		SSOClientSecret: getenv("SSO_CLIENT_SECRET", ""),
		SSORedirectURL:  getenv("SSO_REDIRECT_URL", ""),
	}
	if c.DBDSN == "" {
		c.DBDSN = getenv("DB_DSN", "")
	}
	return c
}

// SQLitePath 返回默认的 SQLite 文件路径。
func (c Config) SQLitePath() string {
	return strings.TrimRight(c.DataDir, `/\`) + string(os.PathSeparator) + "planmaster.db"
}

func getenv(k, def string) string {
	if v := strings.TrimSpace(os.Getenv(k)); v != "" {
		return v
	}
	return def
}

func getenvInt(k string, def int) int {
	if v := strings.TrimSpace(os.Getenv(k)); v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			return n
		}
	}
	return def
}
