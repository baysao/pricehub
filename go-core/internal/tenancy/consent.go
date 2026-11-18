// Consent record (plan 05-01 T3): the login flow persists the customer's
// acceptance of the current ToS/privacy versions on the users row. The
// click-through copy itself lives on the dashboard static pages (spec item
// 44); wording is pending DEBT-018, so only the version constant is defined
// server-side.
package tenancy

import (
	"context"
	"time"
)

// TOSVersion is the consent version the login flow records; bump it whenever
// the ToS/privacy copy materially changes.
const TOSVersion = "tos-v1-2026-11"

// AcceptTOS records acceptance for userID. Idempotent: re-accepting refreshes
// accepted_tos_at to the latest click and keeps the current version.
func (s *TenantStore) AcceptTOS(ctx context.Context, userID, version string) error {
	_, err := s.pool.Exec(ctx,
		`UPDATE users SET accepted_tos_version = $2, accepted_tos_at = now() WHERE id = $1`,
		userID, version)
	return err
}

// TOSStatus returns the consent row for userID. accepted is false when the
// user has not accepted any version yet (empty version from the column
// default, pre-consent-flow logins included).
func (s *TenantStore) TOSStatus(ctx context.Context, userID string) (version string, acceptedAt *time.Time, accepted bool, err error) {
	err = s.pool.QueryRow(ctx,
		`SELECT accepted_tos_version, accepted_tos_at FROM users WHERE id = $1`,
		userID).Scan(&version, &acceptedAt)
	if err != nil {
		return "", nil, false, err
	}
	return version, acceptedAt, version != "", nil
}
