"""pricehub feed collector.

Produces the data plane's quotes: an adapter reads broker ticks, the poller
stamps observed_at and assembles versioned decimal-string batches, the
transport posts them to the core ingest gateway over the shared-secret route.
The real mt5api adapter lands only after the Phase 0 gate-04 evaluation;
everything here speaks to the swappable Adapter interface.
"""

__version__ = "0.1.0"
