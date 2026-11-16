"""AC-3: transport talks to the ingest gateway correctly.

Uses a real localhost HTTP server so the classification (urllib HTTPError vs
URLError) is exercised against actual wire behavior; the injected sleep keeps
backoff timing deterministic and fast.
"""

import json
import threading
from http.server import BaseHTTPRequestHandler, ThreadingHTTPServer

import pytest

from collector.transport import (
    INGEST_BATCH_PATH,
    ROUTE_REASON_CODES,
    RouteEvent,
    TransportAuthError,
    TransportConfig,
    TransportUnavailableError,
    TransportValidationError,
    TransportVersionError,
    IngestTransport,
)

SECRET = "e2e-dev-secret-value"
SECRET_HEADER = "X-Ingest-Secret"

BATCH = {
    "v": 1,
    "feed_id": "feed_exness_mt5_a",
    "source_instance_id": "inst_1",
    "generation": 1,
    "observed_at": "2026-11-16T12:00:00.000Z",
    "batch_id": "batch_test001",
    "quotes": [
        {"symbol": "XAUUSD", "source_symbol": "XAUUSDm", "bid": "3021.120", "ask": "3021.340"}
    ],
}

RESPONSE = {"batch_id": "batch_test001", "accepted": ["XAUUSD"], "rejected": []}


class Recorder:
    """Shared state between test and the in-process server."""

    def __init__(self):
        self.lock = threading.Lock()
        self.requests = []  # (path, secret_header, body_dict)

    def add(self, path, headers, body):
        with self.lock:
            self.requests.append((path, headers.get(SECRET_HEADER), body))


def make_handler(recorder, plan):
    """plan: list of (status, body_bytes) served in order; last one repeats."""

    class Handler(BaseHTTPRequestHandler):
        def do_POST(self):  # noqa: N802 - http.server API
            length = int(self.headers.get("Content-Length", "0"))
            body = json.loads(self.rfile.read(length) or b"{}")
            recorder.add(self.path, dict(self.headers), body)
            with recorder.lock:
                index = min(len(recorder.requests) - 1, len(plan) - 1)
                status, payload = plan[index]
            data = json.dumps(payload).encode("utf-8")
            self.send_response(status)
            self.send_header("Content-Type", "application/json")
            self.send_header("Content-Length", str(len(data)))
            self.end_headers()
            self.wfile.write(data)

        def log_message(self, *args):  # silence request logging
            pass

    return Handler


@pytest.fixture
def cleanup_servers():
    servers = []
    yield servers
    for httpd in servers:
        httpd.shutdown()
        httpd.server_close()


def make_transport_tracked(base_url, plan, recorder, sleep_calls, cleanup_servers):
    handler = make_handler(recorder, plan)
    httpd = ThreadingHTTPServer(("127.0.0.1", 0), handler)
    cleanup_servers.append(httpd)
    threading.Thread(target=httpd.serve_forever, daemon=True).start()
    url = f"http://127.0.0.1:{httpd.server_address[1]}"
    transport = IngestTransport(
        TransportConfig(base_url=url, secret=SECRET),
        sleep=lambda s: sleep_calls.append(s),
    )
    return transport


def test_posts_to_ingest_route_with_secret_header(cleanup_servers):
    recorder = Recorder()
    sleeps = []
    transport = make_transport_tracked(
        "", [(200, RESPONSE)], recorder, sleeps, cleanup_servers
    )
    result = transport.post(BATCH)

    assert len(recorder.requests) == 1
    path, secret_header, body = recorder.requests[0]
    assert path == INGEST_BATCH_PATH
    assert secret_header == SECRET  # the exact header name server.go requires
    assert body["v"] == 1
    assert body["feed_id"] == "feed_exness_mt5_a"
    assert body["quotes"][0]["bid"] == "3021.120"  # decimal STRING on the wire
    assert result.batch_id == "batch_test001"
    assert result.accepted == ("XAUUSD",)
    assert result.rejected == ()


def test_retries_5xx_then_succeeds(cleanup_servers):
    recorder = Recorder()
    sleeps = []
    plan = [(500, {"errors": []}), (200, RESPONSE)]
    transport = make_transport_tracked("", plan, recorder, sleeps, cleanup_servers)
    result = transport.post(BATCH)
    assert result.accepted == ("XAUUSD",)
    assert len(recorder.requests) == 2  # first attempt failed, second succeeded
    assert sleeps == [0.2]  # initial backoff


def test_5xx_exhausts_bounded_retries(cleanup_servers):
    recorder = Recorder()
    sleeps = []
    transport = make_transport_tracked(
        "", [(500, {"errors": []})], recorder, sleeps, cleanup_servers
    )
    with pytest.raises(TransportUnavailableError):
        transport.post(BATCH)
    assert len(recorder.requests) == 4  # max_attempts, bounded - no unbounded loop
    assert sleeps == [0.2, 0.4, 0.8]  # capped exponential ladder


def test_4xx_never_retries(cleanup_servers):
    recorder = Recorder()
    sleeps = []
    plan = [(400, {"data": None, "errors": [{"code": "invalid_parameter", "message": "Malformed batch body.", "details": {}}], "meta": {}})]
    transport = make_transport_tracked("", plan, recorder, sleeps, cleanup_servers)
    with pytest.raises(TransportValidationError):
        transport.post(BATCH)
    assert len(recorder.requests) == 1  # validation errors are hard failures
    assert sleeps == []


def test_wrong_secret_is_auth_failure_without_retry(cleanup_servers):
    recorder = Recorder()
    sleeps = []
    plan = [(401, {"data": None, "errors": [{"code": "unauthenticated", "message": "Missing or invalid ingest secret.", "details": {}}], "meta": {}})]
    transport = make_transport_tracked("", plan, recorder, sleeps, cleanup_servers)
    with pytest.raises(TransportAuthError) as excinfo:
        transport.post(BATCH)
    assert len(recorder.requests) == 1  # no retry loops on auth failure
    assert sleeps == []
    message = str(excinfo.value)
    assert SECRET_HEADER in message  # names the header
    assert SECRET not in message  # never the credential value


def test_version_rejection_is_hard_config_error(cleanup_servers):
    recorder = Recorder()
    sleeps = []
    plan = [(400, {"data": None, "errors": [{"code": "invalid_parameter", "message": "Unsupported batch version.", "details": {"supported": [0, 1]}}], "meta": {}})]
    transport = make_transport_tracked("", plan, recorder, sleeps, cleanup_servers)
    with pytest.raises(TransportVersionError):
        transport.post(BATCH)
    assert len(recorder.requests) == 1
    assert sleeps == []


def test_network_error_retries_then_raises():
    sleeps = []
    # Port 1 on loopback is reserved and refuses connections deterministically.
    transport = IngestTransport(
        TransportConfig(base_url="http://127.0.0.1:1", secret=SECRET, timeout_s=1.0),
        sleep=lambda s: sleeps.append(s),
    )
    with pytest.raises(TransportUnavailableError):
        transport.post(BATCH)
    assert len(sleeps) == 3  # attempted max_attempts times with backoff between


def test_backoff_is_capped(cleanup_servers):
    recorder = Recorder()
    sleeps = []
    transport = make_transport_tracked(
        "", [(503, {"errors": []})], recorder, sleeps, cleanup_servers
    )
    # Stretch the ladder past the cap with a dedicated frozen config.
    capped = IngestTransport(
        TransportConfig(
            base_url=transport._config.base_url,
            secret=SECRET,
            max_attempts=12,
        ),
        sleep=lambda s: sleeps.append(s),
    )
    with pytest.raises(TransportUnavailableError):
        capped.post(BATCH)
    assert sleeps[0] == 0.2
    assert all(s <= 2.0 for s in sleeps)  # backoff_cap_s
    assert len(sleeps) == 11


def test_partial_success_response_parsed(cleanup_servers):
    recorder = Recorder()
    sleeps = []
    plan = [(
        200,
        {
            "batch_id": "batch_x",
            "accepted": ["XAUUSD"],
            "rejected": [{"symbol": "NOPE", "reason": "invalid bid decimal"}],
        },
    )]
    transport = make_transport_tracked("", plan, recorder, sleeps, cleanup_servers)
    result = transport.post(BATCH)
    assert result.accepted == ("XAUUSD",)
    assert len(result.rejected) == 1
    assert result.rejected[0].symbol == "NOPE"
    assert result.rejected[0].reason == "invalid bid decimal"


def test_route_event_reason_codes_are_closed():
    for code in ROUTE_REASON_CODES:
        RouteEvent(feed_id="f", from_instance=None, to_instance="i", reason_code=code, at="t")
    with pytest.raises(ValueError):
        RouteEvent(feed_id="f", from_instance=None, to_instance="i", reason_code="made_up", at="t")
