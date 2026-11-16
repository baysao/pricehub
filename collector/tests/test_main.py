"""AC-4: the supervised main survives adapter crashes and shuts down cleanly."""

import threading

from collector.adapter import AdapterError, MockAdapter
from collector.config import SUPPORTED_CONFIG_VERSION, FeedConfig
from collector.main import INGEST_SECRET_ENV, build_transport, main, run_collector
from collector.transport import IngestTransport, BatchResult, TransportAuthError


def make_config(**overrides) -> FeedConfig:
    values = {
        "version": SUPPORTED_CONFIG_VERSION,
        "feed_id": "feed_exness_mt5_a",
        "source_instance_id": "inst_1",
        "poll_interval_ms": 10,
        "stale_threshold_ms": 5000,
        "ttl_ms": 30000,
        "symbols": ("XAUUSD",),
        "session_calendar": "open",
    }
    values.update(overrides)
    return FeedConfig(**values)


class RecordingTransport:
    def __init__(self, error=None):
        self.batches = []
        self.error = error

    def post(self, batch):
        if self.error is not None:
            raise self.error
        self.batches.append(batch)
        return BatchResult(batch_id="batch_stub", accepted=(), rejected=())

    def post_route_event(self, event):
        pass


def write_feed_yaml(tmp_path, lines):
    path = tmp_path / "feed.yaml"
    path.write_text("\n".join(lines) + "\n", encoding="utf-8")
    return path


VALID_YAML = [
    "version: 1",
    'feed_id: "feed_exness_mt5_a"',
    'source_instance_id: "inst_1"',
    "poll_interval_ms: 1000",
    "stale_threshold_ms: 5000",
    "ttl_ms: 30000",
    "symbols:",
    "  - XAUUSD",
    'session_calendar: "open"',
]


def test_crashed_poll_loop_is_restarted_with_backoff():
    """A poller whose source stays down crashes at the failure limit; main
    must rebuild the loop (restart with backoff) until stop, then exit 0."""
    stop = threading.Event()
    transport = RecordingTransport()
    adapter_builds = []

    def failing_adapter_factory(config):
        # Persistent source failure: the poller exhausts its consecutive
        # limit and exits; supervision is what brings the loop back.
        adapter_builds.append(config.feed_id)
        adapter = MockAdapter(instance_id=config.source_instance_id)
        adapter.set_error(AdapterError("terminal wedged"))
        return adapter

    exit_code = None
    done = threading.Event()

    def supervise():
        nonlocal exit_code
        exit_code = run_collector(
            make_config(),
            transport,
            adapter_factory=failing_adapter_factory,
            stop=stop,
            restart_backoff_initial_s=0.02,
            restart_backoff_cap_s=0.04,
        )
        done.set()

    supervisor = threading.Thread(target=supervise, daemon=True)
    supervisor.start()
    stop.wait(0.5)
    assert len(adapter_builds) >= 2, "supervision must restart the crashed loop"

    stop.set()
    assert done.wait(timeout=5)
    supervisor.join(timeout=5)
    assert exit_code == 0  # clean shutdown after stop, not a config failure
    assert not supervisor.is_alive()
    assert transport.batches == []  # a down source never produced a batch


def test_graceful_shutdown_joins_threads_no_orphans():
    stop = threading.Event()
    transport = RecordingTransport()
    exit_code = None
    done = threading.Event()

    def supervise():
        nonlocal exit_code
        exit_code = run_collector(make_config(), transport, stop=stop)
        done.set()

    supervisor = threading.Thread(target=supervise, daemon=True)
    supervisor.start()
    stop.wait(0.3)
    assert len(transport.batches) >= 1, "the healthy loop must post heartbeats"

    stop.set()
    assert done.wait(timeout=5)
    supervisor.join(timeout=5)

    assert exit_code == 0
    assert not supervisor.is_alive()
    # No orphan poller threads survive shutdown.
    orphans = [t for t in threading.enumerate() if t.name.startswith("poller-")]
    assert orphans == [], [t.name for t in orphans]


def test_fatal_config_error_stops_supervision_without_restart():
    stop = threading.Event()
    transport = RecordingTransport(error=TransportAuthError("ingest rejected X-Ingest-Secret"))
    adapter_builds = []

    def adapter_factory(config):
        adapter_builds.append(config.feed_id)
        return MockAdapter(instance_id=config.source_instance_id)

    exit_code = run_collector(make_config(), transport, adapter_factory=adapter_factory, stop=stop)
    assert exit_code == 1  # hard config error: exit, no restart loop
    assert len(adapter_builds) == 1


def test_missing_secret_fails_fast_with_named_env(tmp_path, monkeypatch, caplog):
    monkeypatch.delenv(INGEST_SECRET_ENV, raising=False)
    config_path = write_feed_yaml(tmp_path, VALID_YAML)
    with caplog.at_level("ERROR"):
        exit_code = main(["--config", str(config_path)])
    assert exit_code == 1
    assert INGEST_SECRET_ENV in caplog.text


def test_invalid_config_fails_before_starting(tmp_path, monkeypatch, caplog):
    monkeypatch.setenv(INGEST_SECRET_ENV, "whatever")
    config_path = write_feed_yaml(
        tmp_path,
        [line.replace("stale_threshold_ms: 5000", "stale_threshold_ms: 500") for line in VALID_YAML],
    )
    with caplog.at_level("ERROR"):
        exit_code = main(["--config", str(config_path)])
    assert exit_code == 1
    assert "stale_threshold_below_poll_interval" in caplog.text


def test_transport_builds_with_config_and_env():
    """build_transport wires base_url + secret from the environment contract."""
    transport = build_transport(make_config(), "http://127.0.0.1:1", "s3cret")
    assert isinstance(transport, IngestTransport)
    assert transport._config.base_url == "http://127.0.0.1:1"
    assert transport._config.secret == "s3cret"
