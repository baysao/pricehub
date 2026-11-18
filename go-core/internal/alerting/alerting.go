// Package alerting implements the Phase 6 alert sidecar (D-020 Telegram-first):
// a small checker that polls health endpoints and dispatches failures through a
// Transport. It runs as its own process (cmd/alertbot) and never crashes when
// credentials are absent — it degrades to log-only polling.
package alerting

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"time"
)

// Transport delivers one alert. Telegram-first per D-020; other transports
// (Lark, email) implement the same interface later.
type Transport interface {
	Send(ctx context.Context, subject, body string) error
}

// TelegramTransport sends alerts via the Telegram Bot API sendMessage.
type TelegramTransport struct {
	Token  string
	ChatID string
	Client *http.Client
}

func (t *TelegramTransport) Send(ctx context.Context, subject, body string) error {
	payload, err := json.Marshal(map[string]string{
		"chat_id": t.ChatID,
		"text":    subject + "\n" + body,
	})
	if err != nil {
		return err
	}
	client := t.Client
	if client == nil {
		client = &http.Client{Timeout: 10 * time.Second}
	}
	url := fmt.Sprintf("https://api.telegram.org/bot%s/sendMessage", t.Token)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(payload))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 300 {
		return fmt.Errorf("telegram sendMessage status %d", resp.StatusCode)
	}
	return nil
}

// Checker polls health URLs and dispatches on state transitions (fail and
// recover). A nil Transport degrades to logging only — never crashes (AC-2).
type Checker struct {
	URLs      []string
	Interval  time.Duration
	Transport Transport
	Logger    *slog.Logger
	Client    *http.Client

	failed map[string]bool
}

func NewChecker(urls []string, interval time.Duration, t Transport, logger *slog.Logger) *Checker {
	if logger == nil {
		logger = slog.Default()
	}
	if interval <= 0 {
		interval = 30 * time.Second
	}
	return &Checker{
		URLs:      urls,
		Interval:  interval,
		Transport: t,
		Logger:    logger,
		Client:    &http.Client{Timeout: 5 * time.Second},
		failed:    map[string]bool{},
	}
}

// Run polls every Interval until ctx is cancelled.
func (c *Checker) Run(ctx context.Context) {
	ticker := time.NewTicker(c.Interval)
	defer ticker.Stop()
	c.Check(ctx)
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			c.Check(ctx)
		}
	}
}

// Check runs one poll pass over all URLs, dispatching only on transitions so a
// persistently-down endpoint alerts once, not every poll.
func (c *Checker) Check(ctx context.Context) {
	for _, url := range c.URLs {
		err := c.probe(ctx, url)
		wasFailed := c.failed[url]
		switch {
		case err != nil && !wasFailed:
			c.failed[url] = true
			c.alert(ctx, "ALERT: health check failing", url+" — "+err.Error())
		case err == nil && wasFailed:
			delete(c.failed, url)
			c.alert(ctx, "RECOVERED: health check ok", url)
		}
	}
}

func (c *Checker) probe(ctx context.Context, url string) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return err
	}
	resp, err := c.Client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 300 {
		return fmt.Errorf("status %d", resp.StatusCode)
	}
	return nil
}

// alert sends via Transport; nil transport (no credentials) logs a warning and
// keeps polling — degraded mode, never crash (AC-2).
func (c *Checker) alert(ctx context.Context, subject, body string) {
	if c.Transport == nil {
		c.Logger.Warn("alert (degraded, no transport configured): " + subject + " — " + body)
		return
	}
	if err := c.Transport.Send(ctx, subject, body); err != nil {
		c.Logger.Error("alert dispatch failed", "subject", subject, "err", err)
	}
}
