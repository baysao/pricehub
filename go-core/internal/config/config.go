// Package config parses env into one struct. Missing required vars are all
// reported at once so an operator fixes them in a single boot.
package config

import (
	"errors"
	"fmt"
	"os"
	"strings"
	"time"
)

type Config struct {
	GoogleClientID     string
	GoogleClientSecret string
	OAuthRedirectURL   string
	OAuthStateKey      string // HMAC key for the signed state/nonce cookie
	PostgresDSN        string
	SessionTTL         time.Duration
	LogLevel           string
	AnnexVersion       string
	SepayWebhookUsername string
	SepayWebhookPassword string
}

// Required returns the variables that must be present; Optional carries defaults.
func required() map[string]*string {
	c := &Config{}
	return map[string]*string{
		"GOOGLE_CLIENT_ID":     &c.GoogleClientID,
		"GOOGLE_CLIENT_SECRET": &c.GoogleClientSecret,
		"OAUTH_REDIRECT_URL":   &c.OAuthRedirectURL,
		"OAUTH_STATE_KEY":      &c.OAuthStateKey,
		"POSTGRES_DSN":         &c.PostgresDSN,
	}
}

func Parse() (Config, error) {
	var missing []string
	c := Config{}
	for name, dst := range required() {
		v := strings.TrimSpace(os.Getenv(name))
		if v == "" {
			missing = append(missing, name)
			continue
		}
		*dst = v
	}
	if len(missing) > 0 {
		return Config{}, fmt.Errorf("missing required env vars: %s", strings.Join(missing, ", "))
	}

	c.SessionTTL = 720 * time.Hour
	if v := os.Getenv("SESSION_TTL"); v != "" {
		d, err := time.ParseDuration(v)
		if err != nil {
			return Config{}, fmt.Errorf("SESSION_TTL: %w", err)
		}
		c.SessionTTL = d
	}
	c.LogLevel = envOr("LOG_LEVEL", "info")
	c.AnnexVersion = envOr("ANNEX_VERSION", "0.1.0")
	c.SepayWebhookUsername = os.Getenv("SEPAY_WEBHOOK_USERNAME")
	c.SepayWebhookPassword = os.Getenv("SEPAY_WEBHOOK_PASSWORD")
	if len(c.OAuthStateKey) < 32 {
		return Config{}, errors.New("OAUTH_STATE_KEY must be at least 32 bytes")
	}
	return c, nil
}

func envOr(name, def string) string {
	if v := strings.TrimSpace(os.Getenv(name)); v != "" {
		return v
	}
	return def
}

// SePayWebhookConfigured reports whether the webhook credentials exist.
func (c Config) SePayWebhookConfigured() bool {
	return c.SepayWebhookUsername != "" && c.SepayWebhookPassword != ""
}

// Complete reports whether every required var is set, for /readyz.
func Complete() bool {
	for name := range required() {
		if strings.TrimSpace(os.Getenv(name)) == "" {
			return false
		}
	}
	return true
}
