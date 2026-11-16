"""HTTP client for the core ingest gateway (AC-3).

Client half of the transport decision made in 04-01: plain POST JSON with a
shared-secret header, outbound-only. The route path, header name and batch
shape are owned by go-core/internal/ingest/server.go (route /ingest/v1/batch,
header X-Ingest-Secret); this module is a client of that contract, not a
co-designer.

Retry policy: 5xx and network errors retry with capped exponential backoff;
4xx NEVER retries — a validation or version rejection is a hard failure that
must surface to the operator instead of hammering the gateway. The shared
secret value is never logged: failures name the header, never the credential.
"""

from __future__ import annotations

import json
import logging
import time
import urllib.error
import urllib.request
from dataclasses import dataclass
from typing import Callable

PROTOCOL_VERSION = 1  # ingest protocolCurrent; the gateway also accepts current-1
INGEST_BATCH_PATH = "/ingest/v1/batch"
SECRET_HEADER = "X-Ingest-Secret"

_log = logging.getLogger(__name__)


class TransportError(Exception):
    """Base: the gateway did not accept the batch."""


class TransportAuthError(TransportError):
    """401/403: the shared secret was rejected. Never retried, never logged."""


class TransportValidationError(TransportError):
    """4xx: the batch was structurally invalid. Hard failure, never retried."""


class TransportVersionError(TransportValidationError):
    """The gateway rejected the batch schema version.

    Version negotiation failure means a config/deploy mismatch (the N-1
    window cannot absorb it), so this is a hard config error, not a retry case.
    """


class TransportUnavailableError(TransportError):
    """5xx or network error, retries exhausted."""


@dataclass(frozen=True)
class RejectedQuote:
    symbol: str
    reason: str


@dataclass(frozen=True)
class BatchResult:
    """The partial-success response from one accepted POST."""

    batch_id: str
    accepted: tuple[str, ...]
    rejected: tuple[RejectedQuote, ...]


@dataclass(frozen=True)
class TransportConfig:
    base_url: str
    secret: str
    timeout_s: float = 5.0
    max_attempts: int = 4
    backoff_initial_s: float = 0.2
    backoff_cap_s: float = 2.0
    protocol_version: int = PROTOCOL_VERSION


# The closed reason-code list, verbatim from migration 0006's route_change_events
# CHECK constraint. 'operator_reset' is reserved for operator action: the poller
# only ever emits primary_up (first observation for the feed) or failover.
ROUTE_REASON_CODES = ("primary_up", "failover", "operator_reset")


@dataclass(frozen=True)
class RouteEvent:
    """A source-instance change observed client-side (AC-2 route-event emission)."""

    feed_id: str
    from_instance: str | None
    to_instance: str
    reason_code: str
    at: str

    def __post_init__(self) -> None:
        if self.reason_code not in ROUTE_REASON_CODES:
            raise ValueError(
                f"reason_code {self.reason_code!r} outside the closed list {ROUTE_REASON_CODES}"
            )
        if not self.to_instance:
            raise ValueError("to_instance must name the new source instance")


def _default_sleep(seconds: float) -> None:
    time.sleep(seconds)


def _backoff(cfg: TransportConfig, attempt: int) -> float:
    # attempt 1 failed -> wait initial; capped exponential growth.
    return min(cfg.backoff_cap_s, cfg.backoff_initial_s * (2 ** (attempt - 1)))


class IngestTransport:
    """Posts versioned batches to /ingest/v1/batch with bounded retry/backoff."""

    def __init__(
        self,
        config: TransportConfig,
        urlopen: Callable[..., object] | None = None,
        sleep: Callable[[float], None] = _default_sleep,
    ) -> None:
        self._config = config
        self._urlopen = urlopen if urlopen is not None else urllib.request.urlopen
        self._sleep = sleep

    def post(self, batch: dict) -> BatchResult:
        """Send one batch; returns the partial-success result or raises.

        4xx raises immediately (TransportAuthError / TransportVersionError /
        TransportValidationError); 5xx and network errors retry up to
        max_attempts then raise TransportUnavailableError.
        """
        cfg = self._config
        body = json.dumps(batch).encode("utf-8")
        last_error: TransportError | None = None
        for attempt in range(1, cfg.max_attempts + 1):
            request = urllib.request.Request(
                cfg.base_url.rstrip("/") + INGEST_BATCH_PATH,
                data=body,
                headers={
                    "Content-Type": "application/json",
                    SECRET_HEADER: cfg.secret,
                },
                method="POST",
            )
            try:
                with self._urlopen(request, timeout=cfg.timeout_s) as response:
                    return self._parse_response(response.read().decode("utf-8"))
            except urllib.error.HTTPError as exc:
                last_error = self._classify_http_error(exc)
                if not isinstance(last_error, TransportUnavailableError):
                    raise last_error from None  # 4xx: never retried
            except (urllib.error.URLError, OSError) as exc:
                last_error = TransportUnavailableError(f"network error: {exc}")
            if attempt < cfg.max_attempts:
                delay = _backoff(cfg, attempt)
                _log.warning(
                    "ingest post failed (attempt %d/%d), retrying in %.2fs",
                    attempt,
                    cfg.max_attempts,
                    delay,
                )
                self._sleep(delay)
        assert last_error is not None  # max_attempts >= 1 guarantees a classified failure
        raise last_error

    def _classify_http_error(self, exc: urllib.error.HTTPError) -> TransportError:
        status = exc.code
        payload = {}
        try:
            payload = json.loads(exc.read().decode("utf-8"))
        except (ValueError, OSError):
            pass  # non-JSON error body: fall back to the status class
        errors = payload.get("errors") or []
        first = errors[0] if errors else {}
        if status in (401, 403):
            # Name the header, never the credential value.
            return TransportAuthError(f"ingest rejected {SECRET_HEADER} (HTTP {status})")
        if status == 400 and "supported" in (first.get("details") or {}):
            return TransportVersionError(
                f"ingest rejected batch version (HTTP 400, supported="
                f"{first['details']['supported']})"
            )
        if 400 <= status < 500:
            return TransportValidationError(f"ingest rejected batch (HTTP {status})")
        return TransportUnavailableError(f"ingest server error (HTTP {status})")

    def _parse_response(self, raw: str) -> BatchResult:
        payload = json.loads(raw)
        # The gateway answers with the section 2 envelope (data holds the batch
        # result); tolerate the unwrapped shape too, since the wire format is
        # owned by server.go and may have landed in either form historically.
        body = payload.get("data")
        if not isinstance(body, dict):
            body = payload
        rejected = tuple(
            RejectedQuote(symbol=item["symbol"], reason=item["reason"])
            for item in body.get("rejected") or []
        )
        return BatchResult(
            batch_id=body.get("batch_id", ""),
            accepted=tuple(body.get("accepted") or []),
            rejected=rejected,
        )

    def post_route_event(self, event: RouteEvent) -> None:
        """Operator-facing record of a source-instance change observed client-side.

        The ingest gateway has no client route-event endpoint by design: 04-01's
        RouteTracker derives the authoritative route_change_events row from the
        source_instance_id on the next batch. This emission is therefore the
        collector's own log stream, carrying only closed-list reason codes.
        """
        _log.info(
            "route_event feed_id=%s from=%s to=%s reason_code=%s at=%s",
            event.feed_id,
            event.from_instance,
            event.to_instance,
            event.reason_code,
            event.at,
        )
