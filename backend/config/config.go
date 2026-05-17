package config

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"

	"github.com/joho/godotenv"
)

type Config struct {
	DBUser             string
	DBPassword         string
	DBHost             string
	DBPort             string
	DBName             string
	DBSSLMode          string
	DBSSLRootCert      string
	CORSAllowedOrigins []string
	CORSAllowedHeaders []string
	BaseURL            string
	SMTPAddr           string
	SMTPUser           string
	SMTPPass           string
	SMTPFrom           string
	SecureCookies      bool
	Domain             string
	EmailLogoURL       string
	GinMode            string
}

func Load() (*Config, error) {
	_, file, _, ok := runtime.Caller(0)
	if !ok {
		return nil, fmt.Errorf("failed to call runtime.Caller")
	}
	backendRoot := filepath.Join(filepath.Dir(file), "..") // construct path to backend/
	envPath := filepath.Join(backendRoot, ".env")

	_ = godotenv.Load(envPath)

	sslMode := os.Getenv("DB_SSLMODE")
	if sslMode == "" {
		sslMode = "require"
	}

	cfg := &Config{
		DBUser:        os.Getenv("DB_USER"),
		DBPassword:    os.Getenv("DB_PASSWORD"),
		DBHost:        os.Getenv("DB_HOST"),
		DBPort:        os.Getenv("DB_PORT"),
		DBName:        os.Getenv("DB_NAME"),
		DBSSLMode:     sslMode,
		DBSSLRootCert: os.Getenv("DB_SSLROOTCERT"),
		BaseURL:       os.Getenv("BASE_URL"),
		SMTPAddr:      os.Getenv("SMTP_ADDR"),
		SMTPUser:      os.Getenv("SMTP_USER"),
		SMTPPass:      os.Getenv("SMTP_PASS"),
		SMTPFrom:      os.Getenv("SMTP_FROM"),
		EmailLogoURL:  strings.TrimSpace(os.Getenv("EMAIL_LOGO_URL")),
		GinMode:       os.Getenv("GIN_MODE"),
	}

	missing := []string{}
	if cfg.DBUser == "" {
		missing = append(missing, "DB_USER")
	}
	if cfg.DBPassword == "" {
		missing = append(missing, "DB_PASSWORD")
	}
	if cfg.DBHost == "" {
		missing = append(missing, "DB_HOST")
	}
	if cfg.DBPort == "" {
		missing = append(missing, "DB_PORT")
	}
	if cfg.DBName == "" {
		missing = append(missing, "DB_NAME")
	}

	if len(missing) > 0 {
		return nil, fmt.Errorf("missing required env vars: %s", strings.Join(missing, ", "))
	}

	allowedOriginsEnv := os.Getenv("CORS_ALLOWED_ORIGINS")
	if allowedOriginsEnv != "" {
		for _, origin := range strings.Split(allowedOriginsEnv, ",") {
			origin = strings.TrimSpace(origin)
			if origin != "" && origin != "*" {
				cfg.CORSAllowedOrigins = append(cfg.CORSAllowedOrigins, origin)
			}
		}
	}
	if len(cfg.CORSAllowedOrigins) == 0 {
		cfg.CORSAllowedOrigins = []string{"http://localhost:5173"}
	}

	allowedHeadersEnv := os.Getenv("CORS_ALLOWED_HEADERS")
	if allowedHeadersEnv != "" {
		for _, header := range strings.Split(allowedHeadersEnv, ",") {
			header = strings.TrimSpace(header)
			if header != "" && header != "*" {
				cfg.CORSAllowedHeaders = append(cfg.CORSAllowedHeaders, header)
			}
		}
	}
	if len(cfg.CORSAllowedHeaders) == 0 {
		cfg.CORSAllowedHeaders = []string{"Content-Type", "X-CSRF-Token"}
	}

	if cfg.BaseURL == "" {
		cfg.BaseURL = "http://localhost:8080"
	}

	secureCookiesEnv := strings.ToLower(strings.TrimSpace(os.Getenv("SECURE_COOKIES")))
	switch secureCookiesEnv {
	case "1", "true", "t", "yes", "y", "on":
		cfg.SecureCookies = true
	case "0", "false", "f", "no", "n", "off":
		cfg.SecureCookies = false
	default:
		if strings.HasPrefix(strings.ToLower(cfg.BaseURL), "https://") {
			cfg.SecureCookies = true
		}
	}

	cfg.Domain = os.Getenv("DOMAIN")

	if cfg.SMTPAddr == "" {
		cfg.SMTPAddr = "localhost:1025"
	}
	if cfg.SMTPFrom == "" {
		cfg.SMTPFrom = "no-reply@example.com"
	}

	if cfg.EmailLogoURL == "" {
		return nil, fmt.Errorf("couldn't find email logo: set EMAIL_LOGO_URL to a publicly accessible https:// URL")
	}
	if !strings.HasPrefix(strings.ToLower(cfg.EmailLogoURL), "https://") {
		return nil, fmt.Errorf("EMAIL_LOGO_URL must use https:// scheme")
	}

	return cfg, nil
}
