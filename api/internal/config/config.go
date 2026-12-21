// Package config reads every setting from the environment.
//
// Secrets (OTP key, database URL, SMTP password) are never committed; see
// .env.example at the repository root for the list.
package config

import (
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

type Config struct {
	Port         string
	DatabaseURL  string
	OTPSecret    []byte
	HoldTTL      time.Duration
	OTPTTL       time.Duration
	MaxAttempts  int
	ResendEvery  time.Duration
	RateLimit    int // endpoints that send mail
	RateCode     int // endpoints that check a code
	RateWindow   time.Duration
	ProxyHops    int
	AllowOrigins []string
	RunMigrate   bool
	Seed         bool
	SMTP         SMTP
}

type SMTP struct {
	Host     string
	Port     int
	User     string
	Password string
	From     string
	TLS      string // "none" for Mailpit, "starttls" or "tls" for a real provider
}

func Load() (Config, error) {
	c := Config{
		Port:         env("PORT", "8080"),
		DatabaseURL:  os.Getenv("DATABASE_URL"),
		HoldTTL:      envDuration("HOLD_TTL", 10*time.Minute),
		OTPTTL:       envDuration("OTP_TTL", 10*time.Minute),
		MaxAttempts:  envInt("OTP_MAX_ATTEMPTS", 5),
		ResendEvery:  envDuration("OTP_RESEND_EVERY", time.Minute),
		RateLimit:    envInt("RATE_LIMIT_REQUESTS", 5),
		RateCode:     envInt("RATE_LIMIT_CODE_REQUESTS", 20),
		RateWindow:   envDuration("RATE_LIMIT_WINDOW", 10*time.Minute),
		ProxyHops:    envInt("TRUSTED_PROXY_HOPS", 0),
		AllowOrigins: splitList(env("CORS_ALLOWED_ORIGINS", "")),
		RunMigrate:   envBool("RUN_MIGRATIONS", true),
		Seed:         envBool("SEED_DEMO_DATA", true),
		SMTP: SMTP{
			Host:     env("SMTP_HOST", "localhost"),
			Port:     envInt("SMTP_PORT", 1025),
			User:     os.Getenv("SMTP_USER"),
			Password: os.Getenv("SMTP_PASSWORD"),
			From:     env("MAIL_FROM", "Seats <seats@localhost>"),
			TLS:      env("SMTP_TLS", "none"),
		},
	}

	if c.DatabaseURL == "" {
		return c, errors.New("DATABASE_URL is required")
	}
	secret := os.Getenv("OTP_SECRET")
	if len(secret) < 16 {
		return c, errors.New("OTP_SECRET is required and must be at least 16 characters")
	}
	c.OTPSecret = []byte(secret)
	return c, nil
}

func env(key, def string) string {
	if v := strings.TrimSpace(os.Getenv(key)); v != "" {
		return v
	}
	return def
}

func envInt(key string, def int) int {
	if v, err := strconv.Atoi(env(key, "")); err == nil {
		return v
	}
	return def
}

func envBool(key string, def bool) bool {
	if v, err := strconv.ParseBool(env(key, "")); err == nil {
		return v
	}
	return def
}

func envDuration(key string, def time.Duration) time.Duration {
	if v, err := time.ParseDuration(env(key, "")); err == nil {
		return v
	}
	return def
}

func splitList(v string) []string {
	if v == "" {
		return nil
	}
	parts := strings.Split(v, ",")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		if p = strings.TrimSpace(p); p != "" {
			out = append(out, p)
		}
	}
	return out
}

func (s SMTP) String() string { return fmt.Sprintf("%s:%d tls=%s", s.Host, s.Port, s.TLS) }
