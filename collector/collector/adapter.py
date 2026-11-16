"""The swappable feed-source interface (AC-2 input side).

The adapter is the ONLY component that knows a broker: the poller, transport
and supervision are source-agnostic. read_snapshot returns prices as decimal
STRINGS exactly as the source platform reports them — the collector never
converts a price through a float (PRD decimal-string rule; the storage
invariant downstream).

mt5api slot: the real adapter (import mt5api, read terminal ticks) lands after
the Phase 0 gate-04 evaluation passes; it implements the same Adapter protocol
and nothing above this file changes. Until then MockAdapter stands in for the
feed source (the collector-sim role).
"""

from __future__ import annotations

from collections.abc import Sequence
from dataclasses import dataclass, field
from datetime import datetime, timezone
from typing import Callable, Protocol


class AdapterError(Exception):
    """The source platform failed to serve a snapshot (transient or fatal)."""


def utc_now_iso() -> str:
    """RFC3339 UTC with millisecond precision, e.g. 2026-11-16T12:00:00.123Z."""
    return datetime.now(timezone.utc).isoformat(timespec="milliseconds").replace("+00:00", "Z")


@dataclass(frozen=True)
class Tick:
    """One broker quote. bid/ask/last/mid/spread are decimal STRINGS, never floats."""

    symbol: str
    source_symbol: str
    bid: str
    ask: str
    last: str | None = None
    mid: str | None = None
    spread: str | None = None


@dataclass(frozen=True)
class Snapshot:
    """One read of the source platform: ticks plus when the broker served them."""

    ticks: tuple[Tick, ...]
    broker_ts: str
    source_instance_id: str


class Adapter(Protocol):
    """The source-agnostic interface every feed adapter implements."""

    def read_snapshot(self, symbols: Sequence[str]) -> Snapshot:
        """Read the latest ticks for symbols; raise AdapterError when unavailable."""
        ...


@dataclass
class MockAdapter:
    """Deterministic in-process feed for tests and the E2E (collector-sim role).

    Test controls: set_error (persistent or one-shot source failure),
    set_instance_id (source reconnect -> poller emits a route event),
    set_ticks (override quoted prices).
    """

    instance_id: str
    clock: Callable[[], str] = utc_now_iso
    _error: Exception | None = None
    _error_one_shot: bool = False
    _ticks: dict[str, Tick] = field(default_factory=dict)

    def set_error(self, error: Exception | None, one_shot: bool = False) -> None:
        self._error = error
        self._error_one_shot = one_shot and error is not None

    def set_instance_id(self, instance_id: str) -> None:
        self.instance_id = instance_id

    def set_ticks(self, ticks: dict[str, Tick]) -> None:
        self._ticks = dict(ticks)

    def read_snapshot(self, symbols: Sequence[str]) -> Snapshot:
        if self._error is not None:
            error = self._error
            if self._error_one_shot:
                self._error = None
            raise error
        broker_ts = self.clock()
        ticks = tuple(
            self._ticks.get(
                sym,
                Tick(
                    symbol=sym,
                    source_symbol=sym + "m",
                    bid="3021.120" if sym == "XAUUSD" else "91000.500",
                    ask="3021.340" if sym == "XAUUSD" else "91002.100",
                    mid="3021.230" if sym == "XAUUSD" else "91001.300",
                    spread="0.220" if sym == "XAUUSD" else "1.600",
                ),
            )
            for sym in symbols
        )
        return Snapshot(ticks=ticks, broker_ts=broker_ts, source_instance_id=self.instance_id)
