"""Supervised collector entrypoint (AC-4): config load, restart with backoff,
graceful shutdown.

V1 supervision is the in-code loop: one thread per feed; a thread that crashes
(failure limit reached, unexpected exception) is restarted with capped
exponential backoff; SIGINT/SIGTERM/SIGBREAK flip a stop event that every
thread observes, and shutdown joins every thread before returning — no orphans.
The OS service wrapper (NSSM / scheduled task) is Phase 6 ops scope.

The ingest endpoint and shared secret come from the environment (12-factor;
the secret never appears in a file, an argv, or a log line).
"""

from __future__ import annotations

import argparse
import logging
import os
import signal
import sys
import threading
from collections.abc import Sequence

from collector.adapter import Adapter, MockAdapter
from collector.config import ConfigError, FeedConfig, load_config
from collector.poller import Poller
from collector.transport import IngestTransport, TransportConfig

INGEST_URL_ENV = "PRICEHUB_INGEST_URL"
INGEST_SECRET_ENV = "PRICEHUB_INGEST_SECRET"
DEFAULT_INGEST_URL = "http://localhost:8080"

RESTART_BACKOFF_INITIAL_S = 1.0
RESTART_BACKOFF_CAP_S = 30.0

_log = logging.getLogger("collector.main")


def build_adapter(config: FeedConfig) -> Adapter:
    """The mt5api slot: gate-04 (Phase 0) decides the real adapter.

    Until that gate passes, MockAdapter stands in for the broker source; it
    implements the same Adapter interface, so swapping it in touches this
    function only.
    """
    return MockAdapter(instance_id=config.source_instance_id)


def build_transport(config: FeedConfig, base_url: str, secret: str) -> IngestTransport:
    return IngestTransport(TransportConfig(base_url=base_url, secret=secret))


def _install_signal_handlers(stop: threading.Event) -> None:
    def request_stop(signum: int, frame: object) -> None:
        _log.info("signal %s received, shutting down", signal.Signals(signum).name)
        stop.set()

    for name in ("SIGINT", "SIGTERM", "SIGBREAK"):
        sig = getattr(signal, name, None)
        if sig is not None:
            try:
                signal.signal(sig, request_stop)
            except (ValueError, OSError):  # not main thread / unsupported on this OS
                pass


def run_collector(
    config: FeedConfig,
    transport: IngestTransport,
    adapter_factory=build_adapter,
    stop: threading.Event | None = None,
    restart_backoff_initial_s: float = RESTART_BACKOFF_INITIAL_S,
    restart_backoff_cap_s: float = RESTART_BACKOFF_CAP_S,
) -> int:
    """Supervise one poller thread per feed until stop or fatal config error.

    Returns 0 on clean shutdown, 1 when a poller hit a hard config error (the
    operator must fix the config/credential; restarting cannot help).
    """
    stop = stop or threading.Event()
    _install_signal_handlers(stop)

    backoff = restart_backoff_initial_s
    while not stop.is_set():
        poller = Poller(config, adapter_factory(config), transport, stop_event=stop)
        thread = threading.Thread(
            target=poller.run,
            name=f"poller-{config.feed_id}",
            daemon=False,
        )
        thread.start()
        while thread.is_alive():
            thread.join(timeout=0.2)
        # Thread ended: stop set (clean), fatal config error, or crash.

        if poller.fatal is not None:
            _log.error("collector exiting: hard config error: %s", poller.fatal)
            return 1

        if stop.is_set():
            break

        # Crash path: restart the loop with capped exponential backoff. A thread
        # that completed cycles before dying resets the ladder: one crash after
        # hours of service should wait 1s, not 30s.
        if poller.cycles > 0:
            backoff = restart_backoff_initial_s
        _log.warning(
            "poller for feed %s crashed, restarting in %.1fs",
            config.feed_id,
            backoff,
        )
        stop.wait(backoff)
        backoff = min(restart_backoff_cap_s, backoff * 2)

    _log.info("collector stopped for feed %s", config.feed_id)
    return 0


def main(argv: Sequence[str] | None = None) -> int:
    parser = argparse.ArgumentParser(description="pricehub feed collector")
    parser.add_argument("--config", required=True, help="path to the feed YAML config")
    parser.add_argument(
        "--log-level",
        default="info",
        choices=("debug", "info", "warning", "error"),
    )
    args = parser.parse_args(argv)

    logging.basicConfig(
        level=getattr(logging, args.log_level.upper()),
        format="%(asctime)s %(levelname)s %(name)s %(message)s",
    )

    base_url = os.environ.get(INGEST_URL_ENV, DEFAULT_INGEST_URL)
    secret = os.environ.get(INGEST_SECRET_ENV, "")
    if not secret:
        # Name the env var, never any credential value.
        _log.error("missing ingest secret: set %s", INGEST_SECRET_ENV)
        return 1

    try:
        config = load_config(args.config)
    except ConfigError as exc:
        _log.error("config rejected: %s", exc)
        return 1

    transport = build_transport(config, base_url, secret)
    _log.info(
        "collector starting feed_id=%s symbols=%s ingest=%s",
        config.feed_id,
        ",".join(config.symbols),
        base_url,
    )
    return run_collector(config, transport)


if __name__ == "__main__":
    sys.exit(main())
