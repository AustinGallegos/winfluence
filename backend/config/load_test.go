package config_test

import (
	"reflect"
	"strings"
	"testing"

	"github.com/AustinGallegos/Parimutuel/backend/config"
)

func setEnv(t *testing.T, env map[string]string) {
	t.Helper()

	keys := []string{
		"DB_USER",
		"DB_PASSWORD",
		"DB_HOST",
		"DB_PORT",
		"DB_NAME",
		"DB_SSLMODE",
		"DB_SSLROOTCERT",
		"CORS_ALLOWED_ORIGINS",
		"CORS_ALLOWED_HEADERS",
		"BASE_URL",
		"SMTP_ADDR",
		"SMTP_FROM",
		"SMTP_USER",
		"SMTP_PASS",
		"SECURE_COOKIES",
		"DOMAIN",
		"EMAIL_LOGO_URL",
		"GIN_MODE",
	}

	for _, key := range keys {
		t.Setenv(key, "")
	}

	for k, v := range env {
		t.Setenv(k, v)
	}
}

func assertConfig(t *testing.T, got, want *config.Config) {
	t.Helper()

	if got.DBUser != want.DBUser || got.DBPassword != want.DBPassword || got.DBHost != want.DBHost ||
		got.DBPort != want.DBPort || got.DBName != want.DBName || got.DBSSLMode != want.DBSSLMode ||
		got.DBSSLRootCert != want.DBSSLRootCert {
		t.Fatalf("unexpected db config: %+v, want %+v", got, want)
	}
	if !reflect.DeepEqual(got.CORSAllowedOrigins, want.CORSAllowedOrigins) {
		t.Fatalf("origins = %v, want %v", got.CORSAllowedOrigins, want.CORSAllowedOrigins)
	}
	if !reflect.DeepEqual(got.CORSAllowedHeaders, want.CORSAllowedHeaders) {
		t.Fatalf("headers = %v, want %v", got.CORSAllowedHeaders, want.CORSAllowedHeaders)
	}
	if got.BaseURL != want.BaseURL {
		t.Fatalf("base url = %s, want %s", got.BaseURL, want.BaseURL)
	}
	if got.SMTPAddr != want.SMTPAddr || got.SMTPFrom != want.SMTPFrom {
		t.Fatalf("smtp config = %s/%s, want %s/%s", got.SMTPAddr, got.SMTPFrom, want.SMTPAddr, want.SMTPFrom)
	}
	if got.SMTPUser != want.SMTPUser || got.SMTPPass != want.SMTPPass {
		t.Fatalf("smtp credentials = %s/%s, want %s/%s", got.SMTPUser, got.SMTPPass, want.SMTPUser, want.SMTPPass)
	}
	if got.SecureCookies != want.SecureCookies {
		t.Fatalf("secure cookies = %v, want %v", got.SecureCookies, want.SecureCookies)
	}
	if got.Domain != want.Domain {
		t.Fatalf("domain = %q, want %q", got.Domain, want.Domain)
	}
	if got.EmailLogoURL != want.EmailLogoURL {
		t.Fatalf("email logo url = %s, want %s", got.EmailLogoURL, want.EmailLogoURL)
	}
	if got.GinMode != want.GinMode {
		t.Fatalf("gin mode = %s, want %s", got.GinMode, want.GinMode)
	}
}

func TestLoad(t *testing.T) {
	defaults := &config.Config{
		DBUser:             "user",
		DBPassword:         "pass",
		DBHost:             "localhost",
		DBPort:             "5432",
		DBName:             "db",
		DBSSLMode:          "require",
		DBSSLRootCert:      "",
		CORSAllowedOrigins: []string{"http://localhost:5173"},
		CORSAllowedHeaders: []string{"Content-Type", "X-CSRF-Token"},
		BaseURL:            "http://localhost:8080",
		SMTPAddr:           "localhost:1025",
		SMTPFrom:           "no-reply@example.com",
		SecureCookies:      false,
		Domain:             "",
		EmailLogoURL:       "https://example.com/logo.png",
		GinMode:            "",
	}

	cases := []struct {
		name        string
		env         map[string]string
		want        *config.Config
		wantErr     bool
		errContains []string
	}{
		{
			name: "defaults",
			env: map[string]string{
				"DB_USER":        "user",
				"DB_PASSWORD":    "pass",
				"DB_HOST":        "localhost",
				"DB_PORT":        "5432",
				"DB_NAME":        "db",
				"EMAIL_LOGO_URL": "https://example.com/logo.png",
			},
			want: defaults,
		},
		{
			name: "custom origins",
			env: map[string]string{
				"DB_USER":              "user",
				"DB_PASSWORD":          "pass",
				"DB_HOST":              "localhost",
				"DB_PORT":              "5432",
				"DB_NAME":              "db",
				"CORS_ALLOWED_ORIGINS": "http://a.com, *, http://b.com,",
				"EMAIL_LOGO_URL":       "https://example.com/logo.png",
			},
			want: &config.Config{
				DBUser:             "user",
				DBPassword:         "pass",
				DBHost:             "localhost",
				DBPort:             "5432",
				DBName:             "db",
				DBSSLMode:          "require",
				DBSSLRootCert:      "",
				CORSAllowedOrigins: []string{"http://a.com", "http://b.com"},
				CORSAllowedHeaders: []string{"Content-Type", "X-CSRF-Token"},
				BaseURL:            "http://localhost:8080",
				SMTPAddr:           "localhost:1025",
				SMTPFrom:           "no-reply@example.com",
				SecureCookies:      false,
				Domain:             "",
				EmailLogoURL:       "https://example.com/logo.png",
				GinMode:            "",
			},
		},
		{
			name: "custom headers",
			env: map[string]string{
				"DB_USER":              "user",
				"DB_PASSWORD":          "pass",
				"DB_HOST":              "localhost",
				"DB_PORT":              "5432",
				"DB_NAME":              "db",
				"CORS_ALLOWED_HEADERS": "Authorization, X-Requested-With, *,",
				"EMAIL_LOGO_URL":       "https://example.com/logo.png",
			},
			want: &config.Config{
				DBUser:             "user",
				DBPassword:         "pass",
				DBHost:             "localhost",
				DBPort:             "5432",
				DBName:             "db",
				DBSSLMode:          "require",
				DBSSLRootCert:      "",
				CORSAllowedOrigins: []string{"http://localhost:5173"},
				CORSAllowedHeaders: []string{"Authorization", "X-Requested-With"},
				BaseURL:            "http://localhost:8080",
				SMTPAddr:           "localhost:1025",
				SMTPFrom:           "no-reply@example.com",
				SecureCookies:      false,
				Domain:             "",
				EmailLogoURL:       "https://example.com/logo.png",
				GinMode:            "",
			},
		},
		{
			name: "custom smtp",
			env: map[string]string{
				"DB_USER":        "user",
				"DB_PASSWORD":    "pass",
				"DB_HOST":        "localhost",
				"DB_PORT":        "5432",
				"DB_NAME":        "db",
				"SMTP_ADDR":      "smtp.example.com:587",
				"SMTP_FROM":      "sender@example.com",
				"EMAIL_LOGO_URL": "https://example.com/logo.png",
			},
			want: &config.Config{
				DBUser:             "user",
				DBPassword:         "pass",
				DBHost:             "localhost",
				DBPort:             "5432",
				DBName:             "db",
				DBSSLMode:          "require",
				DBSSLRootCert:      "",
				CORSAllowedOrigins: []string{"http://localhost:5173"},
				CORSAllowedHeaders: []string{"Content-Type", "X-CSRF-Token"},
				BaseURL:            "http://localhost:8080",
				SMTPAddr:           "smtp.example.com:587",
				SMTPFrom:           "sender@example.com",
				SecureCookies:      false,
				Domain:             "",
				EmailLogoURL:       "https://example.com/logo.png",
				GinMode:            "",
			},
		},
		{
			name: "custom smtp credentials",
			env: map[string]string{
				"DB_USER":        "user",
				"DB_PASSWORD":    "pass",
				"DB_HOST":        "localhost",
				"DB_PORT":        "5432",
				"DB_NAME":        "db",
				"SMTP_USER":      "smtp-user",
				"SMTP_PASS":      "smtp-pass",
				"EMAIL_LOGO_URL": "https://example.com/logo.png",
			},
			want: &config.Config{
				DBUser:             "user",
				DBPassword:         "pass",
				DBHost:             "localhost",
				DBPort:             "5432",
				DBName:             "db",
				DBSSLMode:          "require",
				DBSSLRootCert:      "",
				CORSAllowedOrigins: []string{"http://localhost:5173"},
				CORSAllowedHeaders: []string{"Content-Type", "X-CSRF-Token"},
				BaseURL:            "http://localhost:8080",
				SMTPAddr:           "localhost:1025",
				SMTPUser:           "smtp-user",
				SMTPPass:           "smtp-pass",
				SMTPFrom:           "no-reply@example.com",
				SecureCookies:      false,
				Domain:             "",
				EmailLogoURL:       "https://example.com/logo.png",
				GinMode:            "",
			},
		},
		{
			name: "custom ssl",
			env: map[string]string{
				"DB_USER":        "user",
				"DB_PASSWORD":    "pass",
				"DB_HOST":        "localhost",
				"DB_PORT":        "5432",
				"DB_NAME":        "db",
				"DB_SSLMODE":     "verify-full",
				"DB_SSLROOTCERT": "/certs/ca.crt",
				"EMAIL_LOGO_URL": "https://example.com/logo.png",
			},
			want: &config.Config{
				DBUser:             "user",
				DBPassword:         "pass",
				DBHost:             "localhost",
				DBPort:             "5432",
				DBName:             "db",
				DBSSLMode:          "verify-full",
				DBSSLRootCert:      "/certs/ca.crt",
				CORSAllowedOrigins: []string{"http://localhost:5173"},
				CORSAllowedHeaders: []string{"Content-Type", "X-CSRF-Token"},
				BaseURL:            "http://localhost:8080",
				SMTPAddr:           "localhost:1025",
				SMTPFrom:           "no-reply@example.com",
				SecureCookies:      false,
				Domain:             "",
				EmailLogoURL:       "https://example.com/logo.png",
				GinMode:            "",
			},
		},
		{
			name: "auto secure cookies from https base",
			env: map[string]string{
				"DB_USER":        "user",
				"DB_PASSWORD":    "pass",
				"DB_HOST":        "localhost",
				"DB_PORT":        "5432",
				"DB_NAME":        "db",
				"BASE_URL":       "https://app.example.com",
				"EMAIL_LOGO_URL": "https://example.com/logo.png",
			},
			want: &config.Config{
				DBUser:             "user",
				DBPassword:         "pass",
				DBHost:             "localhost",
				DBPort:             "5432",
				DBName:             "db",
				DBSSLMode:          "require",
				DBSSLRootCert:      "",
				CORSAllowedOrigins: []string{"http://localhost:5173"},
				CORSAllowedHeaders: []string{"Content-Type", "X-CSRF-Token"},
				BaseURL:            "https://app.example.com",
				SMTPAddr:           "localhost:1025",
				SMTPFrom:           "no-reply@example.com",
				SecureCookies:      true,
				Domain:             "",
				EmailLogoURL:       "https://example.com/logo.png",
				GinMode:            "",
			},
		},
		{
			name: "secure cookies explicitly disabled",
			env: map[string]string{
				"DB_USER":        "user",
				"DB_PASSWORD":    "pass",
				"DB_HOST":        "localhost",
				"DB_PORT":        "5432",
				"DB_NAME":        "db",
				"BASE_URL":       "https://app.example.com",
				"SECURE_COOKIES": "false",
				"EMAIL_LOGO_URL": "https://example.com/logo.png",
			},
			want: &config.Config{
				DBUser:             "user",
				DBPassword:         "pass",
				DBHost:             "localhost",
				DBPort:             "5432",
				DBName:             "db",
				DBSSLMode:          "require",
				DBSSLRootCert:      "",
				CORSAllowedOrigins: []string{"http://localhost:5173"},
				CORSAllowedHeaders: []string{"Content-Type", "X-CSRF-Token"},
				BaseURL:            "https://app.example.com",
				SMTPAddr:           "localhost:1025",
				SMTPFrom:           "no-reply@example.com",
				SecureCookies:      false,
				Domain:             "",
				EmailLogoURL:       "https://example.com/logo.png",
				GinMode:            "",
			},
		},
		{
			name: "secure cookies explicitly enabled",
			env: map[string]string{
				"DB_USER":        "user",
				"DB_PASSWORD":    "pass",
				"DB_HOST":        "localhost",
				"DB_PORT":        "5432",
				"DB_NAME":        "db",
				"SECURE_COOKIES": "true",
				"EMAIL_LOGO_URL": "https://example.com/logo.png",
			},
			want: &config.Config{
				DBUser:             "user",
				DBPassword:         "pass",
				DBHost:             "localhost",
				DBPort:             "5432",
				DBName:             "db",
				DBSSLMode:          "require",
				DBSSLRootCert:      "",
				CORSAllowedOrigins: []string{"http://localhost:5173"},
				CORSAllowedHeaders: []string{"Content-Type", "X-CSRF-Token"},
				BaseURL:            "http://localhost:8080",
				SMTPAddr:           "localhost:1025",
				SMTPFrom:           "no-reply@example.com",
				SecureCookies:      true,
				Domain:             "",
				EmailLogoURL:       "https://example.com/logo.png",
				GinMode:            "",
			},
		},
		{
			name: "missing env",
			env: map[string]string{
				"DB_USER":     "",
				"DB_PASSWORD": "",
				"DB_HOST":     "",
				"DB_PORT":     "",
				"DB_NAME":     "",
			},
			wantErr:     true,
			errContains: []string{"DB_USER", "DB_PASSWORD", "DB_HOST", "DB_PORT", "DB_NAME"},
		},
		{
			name: "missing email logo",
			env: map[string]string{
				"DB_USER":     "user",
				"DB_PASSWORD": "pass",
				"DB_HOST":     "localhost",
				"DB_PORT":     "5432",
				"DB_NAME":     "db",
			},
			wantErr:     true,
			errContains: []string{"EMAIL_LOGO_URL", "email logo"},
		},
		{
			name: "http email logo",
			env: map[string]string{
				"DB_USER":        "user",
				"DB_PASSWORD":    "pass",
				"DB_HOST":        "localhost",
				"DB_PORT":        "5432",
				"DB_NAME":        "db",
				"EMAIL_LOGO_URL": "http://example.com/logo.png",
			},
			wantErr:     true,
			errContains: []string{"https:// scheme"},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			setEnv(t, tc.env)

			cfg, err := config.Load()
			if tc.wantErr {
				if err == nil {
					t.Fatalf("expected error but got nil")
				}
				for _, substr := range tc.errContains {
					if !strings.Contains(err.Error(), substr) {
						t.Fatalf("error %v missing substring %s", err, substr)
					}
				}
				return
			}

			if err != nil {
				t.Fatalf("Load returned error: %v", err)
			}

			assertConfig(t, cfg, tc.want)
		})
	}
}
