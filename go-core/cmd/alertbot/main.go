// alertbot is the Phase 6 alert sidecar (D-020 Telegram-first). It polls
// health endpoints and dispatches failures/recoveries to Telegram. Without
// TELEGRAM_BOT_TOKEN/TELEGRAM_CHAT_ID it degrades to log-only polling and
// never crashes.
package main

import (
	"context"
	"log/slog"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"pricehub/core/internal/alerting"
)

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))

	urls := splitEnv("ALERT_HEALTH_URLS")
	if len(urls) == 0 {
		logger.Error("ALERT_HEALTH_URLS is required (comma-separated health endpoints)")
		os.Exit(1)
	}

	interval := 30 * time.Second
	if v := os.Getenv("ALERT_POLL_INTERVAL"); v != "" {
		d, err := time.ParseDuration(v)
		if err != nil || d <= 0 {
			logger.Error("ALERT_POLL_INTERVAL must be a positive duration", "value", v)
			os.Exit(1)
		}
		interval = d
	}

	var transport alerting.Transport
	token := os.Getenv("TELEGRAM_BOT_TOKEN")
	chatID := os.Getenv("TELEGRAM_CHAT_ID")
	if token != "" && chatID != "" {
		transport = &alerting.TelegramTransport{Token: token, ChatID: chatID}
		logger.Info("telegram transport configured")
	} else {
		logger.Warn("TELEGRAM_BOT_TOKEN/TELEGRAM_CHAT_ID not set — degraded mode, alerts go to logs only")
	}
	checker := alerting.NewChecker(urls, interval, transport, logger)

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()
	logger.Info("alertbot started", "urls", len(urls), "interval", interval.String())
	checker.Run(ctx)
	logger.Info("alertbot stopped")
}

func splitEnv(name string) []string {
	v := os.Getenv(name)
	if v == "" {
		return nil
	}
	parts := strings.Split(v, ",")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p != "" {
			out = append(out, p)
		}
	}
	return out
}
