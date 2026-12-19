package main

import (
	"os"
	"path/filepath"
	"strings"
)

type Config struct {
	Port       string
	BaseDir    string
	AuthUser   string
	AuthPass   string
	WebhookURL string
	TTYDPort       string
	TTYDBin        string
	PortalHost     string
	OpenRouterKey   string
	AIGatewayKey    string
	DatabaseURL     string
}

func loadEnv() {
	data, err := os.ReadFile(".env")
	if err != nil {
		return
	}
	for _, line := range strings.Split(string(data), "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		idx := strings.Index(line, "=")
		if idx <= 0 {
			continue
		}
		key := strings.TrimSpace(line[:idx])
		val := strings.TrimSpace(line[idx+1:])
		val = strings.Trim(val, "\"'")
		if os.Getenv(key) == "" {
			os.Setenv(key, val)
		}
	}
}

func loadConfig() Config {
	loadEnv()
	port := getenv("PORT", "PORTAL_PORT")
	if port == "" {
		port = "8080"
	}
	baseDir := getenv("BASE_DIR", "BASEDIR")
	if baseDir == "" {
		if h, err := os.UserHomeDir(); err == nil {
			baseDir = h
		} else {
			baseDir = "."
		}
	}
	authUser := getenv("PORTAL_USER", "PORTAL_USERNAME", "BASIC_AUTH_USER", "AUTH_USER")
	if authUser == "" {
		authUser = "admin"
	}
	authPass := getenv("PORTAL_PASS", "PORTAL_PASSWORD", "BASIC_AUTH_PASS", "AUTH_PASS")
	if authPass == "" {
		authPass = "admin"
	}
	ttydPort := getenv("TTYD_PORT")
	if ttydPort == "" {
		ttydPort = "7681"
	}
	ttydBin := getenv("TTYD_BIN")
	if ttydBin == "" {
		ttydBin = "ttyd"
	}
	// ensure baseDir absolute-ish
	if !filepath.IsAbs(baseDir) {
		if wd, err := os.Getwd(); err == nil {
			baseDir = filepath.Join(wd, baseDir)
		}
	}
	return Config{
		Port:       port,
		BaseDir:    baseDir,
		AuthUser:   authUser,
		AuthPass:   authPass,
		WebhookURL: getenv("DISCORD_WEBHOOK_URL", "DISCORD_WEBHOOK"),
		TTYDPort:   ttydPort,
		TTYDBin:    ttydBin,
		PortalHost:    getenv("PORTAL_HOST", "PUBLIC_HOST"),
		OpenRouterKey:  getenv("OPENROUTER_API_KEY", "OPENROUTER_KEY", "OR_API_KEY"),
		AIGatewayKey:   getenv("AI_GATEWAY_API_KEY", "VERCEL_AI_GATEWAY_API_KEY", "AIGATEWAY_API_KEY"),
		DatabaseURL:    getenv("DATABASE_URL", "NEON_DATABASE_URL", "POSTGRES_URL"),
	}
}
