// Package config parses env into one struct. Missing required vars are all
// reported at once so an operator fixes them in a single boot.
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
	GoogleClientID       string
	GoogleClientSecret   string
	OAuthRedirectURL     string
	OAuthStateKey        string // HMAC key for the signed state/nonce cookie
	PostgresDSN          string
	DBEngine             string // DB_ENGINE: "postgres" (default) or "pgsqlite" (dev only)
	SessionTTL           time.Duration
	LogLevel             string
	AnnexVersion         string
	SepayWebhookUsername string
	SepayWebhookPassword string
	SepayWebhookSecret   string // optional HMAC secret for webhook signature verification (CONTRACT §9 P2)
	IngestSharedSecret   string // optional; the ingest route mounts only when set
	QuoteTTL             time.Duration
	QuoteStale           time.Duration
	SSEPollInterval      time.Duration // stream poll cadence until gate-04 per-feed config
	SSEKeepalive         time.Duration // section 6 keep-alive interval
	SSEIdleResend        time.Duration // section 6 idle re-send cap
	SSESaturation        time.Duration // section 6 sustained-saturation window
	ReconcileInterval    time.Duration // SweepExpired cadence, clamped 5-15 min (DEBT-011); 0 disables
}

// required returns the variables that must be present, bound to c's fields;
// Optional carries defaults. The pointers MUST target the caller's Config:
// a throwaway struct here would make Parse write every variable into a
// discarded value (the core booted with empty required config).
func required(c *Config) map[string]*string {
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
	for name, dst := range required(&c) {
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
	c.DBEngine = envOr("DB_ENGINE", "postgres")
	c.AnnexVersion = envOr("ANNEX_VERSION", "0.1.0")
	c.SepayWebhookUsername = os.Getenv("SEPAY_WEBHOOK_USERNAME")
	c.SepayWebhookPassword = os.Getenv("SEPAY_WEBHOOK_PASSWORD")
	c.SepayWebhookSecret = os.Getenv("SEPAY_WEBHOOK_SECRET")
	c.IngestSharedSecret = os.Getenv("INGEST_SHARED_SECRET")
	c.QuoteTTL = 30 * time.Second
	if v := os.Getenv("QUOTE_TTL_MS"); v != "" {
		ms, err := strconv.Atoi(v)
		if err != nil {
			return Config{}, fmt.Errorf("QUOTE_TTL_MS: %w", err)
		}
		c.QuoteTTL = time.Duration(ms) * time.Millisecond
	}
	c.QuoteStale = 5 * time.Second
	if v := os.Getenv("QUOTE_STALE_MS"); v != "" {
		ms, err := strconv.Atoi(v)
		if err != nil {
			return Config{}, fmt.Errorf("QUOTE_STALE_MS: %w", err)
		}
		c.QuoteStale = time.Duration(ms) * time.Millisecond
	}
	// SSE stream knobs (CONTRACT.md section 6): contract defaults, shrinkable
	// in test environments via the _MS env vars.
	c.SSEPollInterval = 5 * time.Second
	if v := os.Getenv("SSE_POLL_INTERVAL_MS"); v != "" {
		ms, err := strconv.Atoi(v)
		if err != nil {
			return Config{}, fmt.Errorf("SSE_POLL_INTERVAL_MS: %w", err)
		}
		c.SSEPollInterval = time.Duration(ms) * time.Millisecond
	}
	c.SSEKeepalive = 15 * time.Second
	if v := os.Getenv("SSE_KEEPALIVE_MS"); v != "" {
		ms, err := strconv.Atoi(v)
		if err != nil {
			return Config{}, fmt.Errorf("SSE_KEEPALIVE_MS: %w", err)
		}
		c.SSEKeepalive = time.Duration(ms) * time.Millisecond
	}
	c.SSEIdleResend = 30 * time.Second
	if v := os.Getenv("SSE_IDLE_RESEND_MS"); v != "" {
		ms, err := strconv.Atoi(v)
		if err != nil {
			return Config{}, fmt.Errorf("SSE_IDLE_RESEND_MS: %w", err)
		}
		c.SSEIdleResend = time.Duration(ms) * time.Millisecond
	}
	c.SSESaturation = 60 * time.Second
	if v := os.Getenv("SSE_SATURATION_MS"); v != "" {
		ms, err := strconv.Atoi(v)
		if err != nil {
			return Config{}, fmt.Errorf("SSE_SATURATION_MS: %w", err)
		}
		c.SSESaturation = time.Duration(ms) * time.Millisecond
	}
	// Reconcile sweep cadence (DEBT-011): PLANNING degradation rules pin the
	// expiry sweep between 5 and 15 minutes; 0 disables the sweep goroutine.
	c.ReconcileInterval = 10 * time.Minute
	if v := os.Getenv("RECONCILE_INTERVAL"); v != "" {
		d, err := time.ParseDuration(v)
		if err != nil {
			return Config{}, fmt.Errorf("RECONCILE_INTERVAL: %w", err)
		}
		if d < 0 {
			return Config{}, fmt.Errorf("RECONCILE_INTERVAL must be >= 0, got %s", d)
		}
		if d > 0 && d < 5*time.Minute {
			d = 5 * time.Minute
		}
		if d > 15*time.Minute {
			d = 15 * time.Minute
		}
		c.ReconcileInterval = d
	}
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
	for name := range required(&Config{}) {
		if strings.TrimSpace(os.Getenv(name)) == "" {
			return false
		}
	}
	return true
}
