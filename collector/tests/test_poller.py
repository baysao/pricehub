"""AC-2: the poller produces contract-shaped batches and survives failures."""

import re
import threading

from collector.adapter import AdapterError, MockAdapter, Tick
from collector.config import SUPPORTED_CONFIG_VERSION, FeedConfig
from collector.poller import Poller, PollerError
from collector.transport import (
    PROTOCOL_VERSION,
    RejectedQuote,
    RouteEvent,
    TransportAuthError,
    BatchResult,
)

DECIMAL_RE = re.compile(r"^[0-9]+(\.[0-9]+)?$")


def make_config(**overrides) -> FeedConfig:
    values = {
        "version": SUPPORTED_CONFIG_VERSION,
        "feed_id": "feed_exness_mt5_a",
        "source_instance_id": "inst_1",
        "poll_interval_ms": 5,
        "stale_threshold_ms": 5000,
        "ttl_ms": 30000,
        "symbols": ("XAUUSD", "BTCUSD"),
        "session_calendar": "open",
    }
    values.update(overrides)
    return FeedConfig(**values)


class RecordingTransport:
    """Stub transport: records batches and route events; can raise on post."""

    def __init__(self, error=None):
        self.batches = []
        self.route_events = []
        self.error = error
        self.post_count = 0
        self.lock = threading.Lock()

    def post(self, batch):
        with self.lock:
            self.post_count += 1
            if self.error is not None:
                raise self.error
            self.batches.append(batch)
        return BatchResult(batch_id="batch_stub", accepted=(), rejected=())

    def post_route_event(self, event: RouteEvent):
        self.route_events.append(event)


class StepClock:
    """Returns successive fixed stamps so read-order is observable."""

    def __init__(self):
        self.calls = []

    def __call__(self):
        index = len(self.calls)
        self.calls.append(f"2026-11-16T12:00:0{index % 10}.000Z")
        return self.calls[-1]


def run_poller_cycles(poller, cycles):
    """Drive poll_once directly for deterministic single-cycle assertions."""
    return [poller.poll_once() for _ in range(cycles)]


def test_one_cycle_emits_contract_shaped_batch():
    clock = StepClock()
    adapter = MockAdapter(instance_id="inst_1", clock=clock)
    transport = RecordingTransport()
    poller = Poller(make_config(), adapter, transport, clock=clock)

    result = run_poller_cycles(poller, 1)[0]

    assert len(transport.batches) == 1
    batch = transport.batches[0]
    assert batch["v"] == PROTOCOL_VERSION == 1
    assert batch["feed_id"] == "feed_exness_mt5_a"
    assert batch["source_instance_id"] == "inst_1"
    assert batch["generation"] == 1
    assert batch["observed_at"] == clock.calls[0]  # stamped at read time
    assert batch["batch_id"].startswith("batch_")
    assert [q["symbol"] for q in batch["quotes"]] == ["XAUUSD", "BTCUSD"]
    for quote in batch["quotes"]:
        assert quote["broker_ts"] == clock.calls[1]  # the snapshot's broker stamp
        assert quote["source_symbol"] == quote["symbol"] + "m"
        for field_name in ("bid", "ask", "mid", "spread"):
            assert isinstance(quote[field_name], str), field_name
            assert DECIMAL_RE.match(quote[field_name]), quote[field_name]
    assert result is not None


def test_prices_are_decimal_strings_never_floats():
    adapter = MockAdapter(instance_id="inst_1")
    # Inject a float where a decimal string belongs: the poller must refuse.
    adapter.set_ticks({"XAUUSD": Tick("XAUUSD", "XAUUSDm", 3021.12, "3021.340")})
    transport = RecordingTransport()
    poller = Poller(make_config(symbols=("XAUUSD",)), adapter, transport)

    try:
        poller.poll_once()
        raised = None
    except PollerError as exc:
        raised = exc

    assert raised is not None
    assert transport.post_count == 0  # no partial batch ever leaves the process


def test_adapter_failure_keeps_loop_alive_and_emits_nothing():
    adapter = MockAdapter(instance_id="inst_1")
    adapter.set_error(AdapterError("terminal disconnected"), one_shot=False)
    transport = RecordingTransport()
    stop = threading.Event()
    poller = Poller(
        make_config(),
        adapter,
        transport,
        stop_event=stop,
        max_consecutive_failures=1000,  # high limit: this test pins keep-alive, not the crash
    )
    thread = threading.Thread(target=poller.run, daemon=True)
    thread.start()

    # Well past one poll interval the loop must still be alive (no crash on
    # the first failure), and nothing may have been posted.
    stop.wait(0.2)
    assert thread.is_alive()
    assert transport.post_count == 0

    stop.set()
    thread.join(timeout=2)
    assert not thread.is_alive()
    assert transport.post_count == 0  # never a partial batch


def test_consecutive_failure_limit_crashes_thread():
    adapter = MockAdapter(instance_id="inst_1")
    adapter.set_error(AdapterError("down"), one_shot=False)
    transport = RecordingTransport()
    poller = Poller(
        make_config(),
        adapter,
        transport,
        max_consecutive_failures=2,
    )
    poller.run()  # returns when the limit trips
    assert transport.post_count == 0
    assert poller.fatal is None  # a source failure is a crash, not a config error


def test_instance_change_emits_route_event_with_closed_list_reason():
    adapter = MockAdapter(instance_id="inst_1")
    transport = RecordingTransport()
    poller = Poller(make_config(), adapter, transport)

    run_poller_cycles(poller, 1)
    adapter.set_instance_id("inst_2")
    run_poller_cycles(poller, 1)

    reasons = [(e.from_instance, e.to_instance, e.reason_code) for e in transport.route_events]
    assert reasons == [
        (None, "inst_1", "primary_up"),  # first observation
        ("inst_1", "inst_2", "failover"),  # source reconnect
    ]
    assert all(e.reason_code in ("primary_up", "failover", "operator_reset") for e in transport.route_events)
    # Generation advances with the instance change (informational; the server
    # owns the authoritative value).
    assert transport.batches[0]["generation"] == 1
    assert transport.batches[1]["generation"] == 2


def test_same_instance_does_not_re_emit_route_event():
    adapter = MockAdapter(instance_id="inst_1")
    transport = RecordingTransport()
    poller = Poller(make_config(), adapter, transport)
    run_poller_cycles(poller, 3)
    assert len(transport.route_events) == 1
    assert all(batch["source_instance_id"] == "inst_1" for batch in transport.batches)


def test_heartbeat_cadence_posts_one_batch_per_interval():
    adapter = MockAdapter(instance_id="inst_1")
    transport = RecordingTransport()
    stop = threading.Event()
    poller = Poller(make_config(poll_interval_ms=10), adapter, transport, stop_event=stop)
    thread = threading.Thread(target=poller.run, daemon=True)
    thread.start()
    stop.wait(0.15)
    stop.set()
    thread.join(timeout=2)

    assert not thread.is_alive()
    assert poller.fatal is None
    assert transport.post_count >= 2  # one heartbeat per poll interval
    batch_ids = {b["batch_id"] for b in transport.batches}
    assert len(batch_ids) == transport.post_count  # every heartbeat has a fresh id


def test_auth_error_is_fatal_to_the_loop():
    adapter = MockAdapter(instance_id="inst_1")
    transport = RecordingTransport(error=TransportAuthError("ingest rejected X-Ingest-Secret"))
    poller = Poller(make_config(), adapter, transport)
    poller.run()
    assert poller.fatal is not None
    assert transport.post_count == 1  # one hard failure, no retries


def test_rejected_quotes_surface_in_result():
    adapter = MockAdapter(instance_id="inst_1")
    transport = RecordingTransport()
    transport.error = None
    poller = Poller(make_config(symbols=("XAUUSD",)), adapter, transport)
    # Force the stub to report a server-side rejection for this batch.
    transport.post = lambda batch: BatchResult(  # type: ignore[method-assign]
        batch_id="batch_stub",
        accepted=(),
        rejected=(RejectedQuote(symbol="XAUUSD", reason="invalid bid decimal"),),
    )
    result = run_poller_cycles(poller, 1)[0]
    assert result is not None
    assert result.rejected[0].reason == "invalid bid decimal"
