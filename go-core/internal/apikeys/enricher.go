package apikeys

import "context"

// UsageEnricher fills the section 14 usage payload in place. Declared here so
// apikeys needs no import of the data plane (usage/counter_test.go imports
// apikeys; the reverse edge would cycle). marketdata provides the adapter.
// Err return = enricher fault: the caller serves the base payload unchanged.
type UsageEnricher interface {
	EnrichUsage(ctx context.Context, kc APIKeyContext, data map[string]any) error
}
