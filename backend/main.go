package main

import (
	"context"
	"database/sql"
	"log"
	"net"
	"net/http"
	"net/url"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/AustinGallegos/Parimutuel/backend/config"
	"github.com/AustinGallegos/Parimutuel/backend/db"
	"github.com/AustinGallegos/Parimutuel/backend/email"
	"github.com/AustinGallegos/Parimutuel/backend/realtime"
	"github.com/AustinGallegos/Parimutuel/backend/routes"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
	_ "github.com/lib/pq"
)

func main() {
	_ = godotenv.Load()

	cfg, err := config.Load()
	if err != nil {
		log.Fatal("invalid configuration:", err)
	}

	dsnURL := &url.URL{Scheme: "postgresql"}
	if cfg.DBPassword != "" {
		dsnURL.User = url.UserPassword(cfg.DBUser, cfg.DBPassword)
	} else {
		dsnURL.User = url.User(cfg.DBUser)
	}
	dsnURL.Host = net.JoinHostPort(cfg.DBHost, cfg.DBPort)
	dsnURL.Path = "/" + cfg.DBName

	query := url.Values{}
	query.Set("sslmode", cfg.DBSSLMode)
	if cfg.DBSSLRootCert != "" {
		query.Set("sslrootcert", cfg.DBSSLRootCert)
	}
	dsnURL.RawQuery = query.Encode()
	dsn := dsnURL.String()

	conn, err := sql.Open("postgres", dsn)
	if err != nil {
		log.Fatal("cannot connect to db:", err)
	}
	if err := conn.Ping(); err != nil {
		log.Fatal("cannot ping db:", err)
	}
	defer conn.Close()

	store := db.NewStore(conn)

	notifier, err := realtime.NewNotifier(dsn)
	if err != nil {
		log.Fatal("cannot start realtime notifier:", err)
	}
	defer notifier.Close()

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	if cfg.GinMode == "release" {
		gin.SetMode(gin.ReleaseMode)
	}
	r := gin.Default()

	allowedOrigins := cfg.CORSAllowedOrigins

	corsCfg := cors.Config{
		AllowOrigins:     allowedOrigins,
		AllowHeaders:     cfg.CORSAllowedHeaders,
		AllowMethods:     []string{"GET", "POST", "OPTIONS"},
		AllowCredentials: true,
	}
	r.Use(cors.New(corsCfg))

	sender := &email.SMTPSender{Addr: cfg.SMTPAddr, Username: cfg.SMTPUser, Password: cfg.SMTPPass, From: cfg.SMTPFrom}
	frontendURL := "/"
	if len(allowedOrigins) > 0 {
		frontendURL = allowedOrigins[0]
	}
	cookieCfg := routes.CookieConfig{Secure: cfg.SecureCookies, Domain: cfg.Domain}
	routes.SetupRoutes(r, store, sender, frontendURL, cfg.BaseURL, cfg.EmailLogoURL, notifier, cookieCfg)

	srv := &http.Server{
		Addr:    ":8080",
		Handler: r,
	}
	go func() {
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("listen: %v", err)
		}
	}()

	<-ctx.Done()
	log.Println("shutting down server...")

	shutCtx, shutdownCancel := context.WithTimeout(ctx, 5*time.Second)
	defer shutdownCancel()
	if err := srv.Shutdown(shutCtx); err != nil {
		log.Printf("graceful shutdown failed: %v", err)
	}
}
