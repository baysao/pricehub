"""Per-feed poll loop (AC-2): snapshot -> observed_at stamp -> batch -> transport.

One poll cycle is one heartbeat: each cycle stamps observed_at at read time,
assembles a contract-shaped batch with bid/ask as decimal STRINGS (the collector
never converts a price through a float), and posts it. The ingest BatchHook on
the server turns each accepted batch into the collector last-seen signal, so
the poll cadence IS the heartbeat cadence.

Failure semantics: a source or gateway failure inside one cycle is logged and
the loop keeps running (no partial batch is ever emitted — nothing is posted
unless the full batch assembled). Persistent failure trips the consecutive
limit and the thread exits, which hands control to the supervised restart in
main.py. Auth/version rejections are hard config errors: the thread exits
immediately with a fatal marker so supervision does not mindlessly restart.
"""

from __future__ import annotations

import logging
import threading
import uuid
from typing import Callable

from collector.adapter import Adapter, AdapterError, Snapshot, utc_now_iso
from collector.config import FeedConfig
from collector.transport import (
    BatchResult,
    IngestTransport,
    PROTOCOL_VERSION,
    RouteEvent,
    TransportAuthError,
    TransportError,
    TransportValidationError,
)

_log = logging.getLogger(__name__)

# Hard config errors: restarting the loop cannot fix a rejected credential, an
# unsupported batch version, or a structurally rejected batch. These stop the
# poller immediately (supervision does not restart); only 5xx/network faults
# take the restart-with-backoff path.
FATAL_ERRORS = (TransportAuthError, TransportValidationError)

DEFAULT_MAX_CONSECUTIVE_FAILURES = 5


class PollerError(Exception):
    """The poller could not assemble a contract-shaped batch."""


def _decimal_string(value: str | None, field_name: str, symbol: str) -> str | None:
    if value is None:
        return None
    if not isinstance(value, str):
        # A float here would be the decimal-string invariant leaking in.
        raise PollerError(
            f"price field {field_name!r} for {symbol} must be a str, got {type(value)}"
        )
    return value


class Poller:
    """Runs the per-feed loop; owns instance tracking and route-event emission."""

    def __init__(
        self,
        config: FeedConfig,
        adapter: Adapter,
        transport: IngestTransport,
        stop_event: threading.Event | None = None,
        clock: Callable[[], str] = utc_now_iso,
        max_consecutive_failures: int = DEFAULT_MAX_CONSECUTIVE_FAILURES,
    ) -> None:
        self.config = config
        self.adapter = adapter
        self.transport = transport
        self.stop_event = stop_event or threading.Event()
        self.clock = clock
        self.max_consecutive_failures = max_consecutive_failures
        self.fatal: TransportAuthError | TransportValidationError | None = None
        self.cycles = 0
        self._last_instance: str | None = None
        self._generation = 1

    def poll_once(self) -> BatchResult | None:
        """One cycle. Returns the batch result, or None when nothing was posted.

        observed_at is stamped at read time, around the adapter call. Any
        failure before the post means no batch leaves this process.
        """
        observed_at = self.clock()
        snapshot = self.adapter.read_snapshot(self.config.symbols)
        self._track_route(snapshot)
        batch = self._assemble(observed_at, snapshot)
        result = self.transport.post(batch)
        _log.info(
            "batch posted feed_id=%s batch_id=%s accepted=%d rejected=%d generation=%d",
            self.config.feed_id,
            result.batch_id,
            len(result.accepted),
            len(result.rejected),
            self._generation,
        )
        return result

    def _track_route(self, snapshot: Snapshot) -> None:
        instance = snapshot.source_instance_id
        if not instance:
            raise PollerError("adapter returned an empty source_instance_id")
        if instance == self._last_instance:
            return
        reason = "primary_up" if self._last_instance is None else "failover"
        if reason == "failover":
            # Informational local generation: the server's RouteTracker owns
            # the authoritative value and is never validated against this.
            self._generation += 1
        event = RouteEvent(
            feed_id=self.config.feed_id,
            from_instance=self._last_instance,
            to_instance=instance,
            reason_code=reason,
            at=self.clock(),
        )
        self.transport.post_route_event(event)
        self._last_instance = instance

    def _assemble(self, observed_at: str, snapshot: Snapshot) -> dict:
        quotes = []
        for tick in snapshot.ticks:
            quote = {
                "symbol": tick.symbol,
                "source_symbol": tick.source_symbol,
                "bid": _decimal_string(tick.bid, "bid", tick.symbol),
                "ask": _decimal_string(tick.ask, "ask", tick.symbol),
                "broker_ts": snapshot.broker_ts,
            }
            for optional, name in (
                (tick.last, "last"),
                (tick.mid, "mid"),
                (tick.spread, "spread"),
            ):
                value = _decimal_string(optional, name, tick.symbol)
                if value is not None:
                    quote[name] = value
            quotes.append(quote)
        return {
            "v": PROTOCOL_VERSION,
            "feed_id": self.config.feed_id,
            "source_instance_id": snapshot.source_instance_id,
            "generation": self._generation,
            "observed_at": observed_at,
            "batch_id": "batch_" + uuid.uuid4().hex,
            "quotes": quotes,
        }

    def run(self) -> None:
        """Thread body: loop until stop_event or a fatal/crash condition.

        Adapter or gateway failures are logged per cycle and keep the loop
        alive; after max_consecutive_failures in a row the thread exits so the
        supervised restart path in main takes over with backoff.
        """
        consecutive_failures = 0
        while not self.stop_event.is_set():
            try:
                self.poll_once()
                self.cycles += 1
                consecutive_failures = 0
            except FATAL_ERRORS as exc:
                self.fatal = exc
                _log.error("fatal config error, poller stopping: %s", exc)
                return
            except (AdapterError, PollerError, TransportError) as exc:
                consecutive_failures += 1
                _log.warning(
                    "poll cycle failed (%d consecutive): %s",
                    consecutive_failures,
                    exc,
                )
                if consecutive_failures >= self.max_consecutive_failures:
                    _log.error("consecutive failure limit reached, poller crashing")
                    return
            self.stop_event.wait(self.config.poll_interval_ms / 1000)
