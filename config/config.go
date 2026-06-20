package config

import (
	"fmt"
	"os"
	"strings"
)

type Config struct {
	Port                 string
	DBHost, DBPort       string
	DBUser, DBPassword   string
	DBName, DBSSLMode    string
	RedisAddr            string
	RedisPassword        string
	JWTSecret            []byte
	AIApiURL             string
	AIApiKey             string
	AllowedOutboundHosts map[string]struct{}
}

// Load lê a configuração exclusivamente de variáveis de ambiente — nunca de
// arquivos versionados no repositório (.env é git-ignored, ver .env.example).
// Falha de forma explícita (fail-fast) se um segredo obrigatório faltar.
func Load() (*Config, error) {
	cfg := &Config{
		Port:          getEnv("PORT", "8080"),
		DBHost:        getEnv("DB_HOST", "postgres"),
		DBPort:        getEnv("DB_PORT", "5432"),
		DBUser:        os.Getenv("DB_USER"),
		DBPassword:    os.Getenv("DB_PASSWORD"),
		DBName:        os.Getenv("DB_NAME"),
		DBSSLMode:     getEnv("DB_SSLMODE", "disable"),
		RedisAddr:     getEnv("REDIS_ADDR", "redis:6379"),
		RedisPassword: os.Getenv("REDIS_PASSWORD"),
		AIApiURL:      os.Getenv("AI_API_URL"),
		AIApiKey:      os.Getenv("AI_API_KEY"),
	}

	secret := os.Getenv("JWT_SECRET")
	if secret == "" {
		return nil, fmt.Errorf("JWT_SECRET is required")
	}
	cfg.JWTSecret = []byte(secret)

	cfg.AllowedOutboundHosts = parseAllowedHosts(os.Getenv("ALLOWED_OUTBOUND_HOSTS"))

	if cfg.DBUser == "" || cfg.DBPassword == "" || cfg.DBName == "" {
		return nil, fmt.Errorf("DB_USER, DB_PASSWORD and DB_NAME are required")
	}

	return cfg, nil
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func parseAllowedHosts(raw string) map[string]struct{} {
	hosts := make(map[string]struct{})
	for _, h := range strings.Split(raw, ",") {
		h = strings.TrimSpace(h)
		if h != "" {
			hosts[h] = struct{}{}
		}
	}
	return hosts
}
