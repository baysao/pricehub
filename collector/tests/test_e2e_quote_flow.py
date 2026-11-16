"""AC-5: the black-box E2E quote flow — collector -> ingest -> cache -> REST.

Topology (black-box; no core source edits):
- kiri compose brings up the project postgres (D-010), with a temporary
  override file publishing it on 127.0.0.1:55433 so the host-side core can
  reach it. Readiness waits: pg_isready loop (L-013) then core /healthz.
- The core API runs as a host process built from go-core (the compose
  core-api service is still the Phase-2 scaffold stub: sleep infinity, no
  HTTP). The fixture removes that stub so port 8080 is free, boots the real
  binary (migrations run at startup) and restores the compose service at the
  end so `kiri compose ps` shows the stack as found.
- Seed fixtures (users/workspaces/plans/subscriptions/entitlements/api_keys/
  route_states) are idempotent SQL against the compose postgres via
  `kiri compose exec -T postgres psql`.
- The collector runs as a subprocess (`python -m collector.main`) with the
  MockAdapter feed and the real transport posting to 127.0.0.1:8080.

Test order matters for the negative control (L-005): the wrong-secret test
runs BEFORE the collector pushes anything, so "no quote served" is provable.
"""

from __future__ import annotations

import hashlib
import io
import json
import os
import re
import signal
import subprocess
import sys
import time
import urllib.error
import urllib.request
from pathlib import Path

import pytest

from collector.transport import (
    IngestTransport,
    TransportConfig,
    TransportVersionError,
)

REPO_ROOT = Path(__file__).resolve().parents[2]
COLLECTOR_DIR = REPO_ROOT / "collector"
FEED_YAML = COLLECTOR_DIR / "config" / "feed-001.yaml"
COMPOSE_FILE = REPO_ROOT / "docker-compose.yml"
GO_CORE_DIR = REPO_ROOT / "go-core"
PG_HOST_PORT = 55433
CORE_BASE_URL = "http://127.0.0.1:8080"

FEED_ID = "feed_exness_mt5_a"  # gate-01 placeholder naming (CONTRACT.md section 14)
INSTANCE_ID = "src_e2e_7f21"
API_KEYID = "e2etest01"
API_SECRET = "e2e-dev-secret-9f2c41e7"  # dev-only e2e fixture credential
API_KEY = f"ph_{API_KEYID}_{API_SECRET}"
# The ingest shared secret: derived per fixture credential, passed by env,
# never logged.
INGEST_SECRET = "e2e-ingest-" + hashlib.sha256(API_SECRET.encode()).hexdigest()[:16]

# No bare-float prices anywhere on the wire: a digit right after the colon on a
# price field would be a JSON number (float/int), never a decimal STRING.
BARE_FLOAT_RE = re.compile(r'"(?:bid|ask|last|mid|spread)":\s*-?\d')
DECIMAL_STRING_RE = re.compile(r'"(?:bid|ask|mid|spread)":\s*"[0-9]+(\.[0-9]+)?"')

_OVERRIDE: Path | None = None


def _override_path() -> Path:
    if _OVERRIDE is None:
        raise RuntimeError("compose override not created yet")
    return _OVERRIDE


def kiri_compose(*args: str, input: str | None = None) -> subprocess.CompletedProcess:
    return subprocess.run(
        ["kiri", "compose", "-f", str(COMPOSE_FILE), "-f", str(_override_path()), *args],
        cwd=REPO_ROOT, capture_output=True, text=True, timeout=180, input=input,
    )


def _http_json(path: str, api_key: str | None = None, method: str = "GET",
               body: bytes | None = None, headers: dict | None = None,
               attempts: int = 4):
    # The kiri port relay releases 127.0.0.1:8080 asynchronously after the
    # compose core-api stub is removed, so early requests can be reset; retry
    # transient connection faults (status/HTTP errors are returned as-is).
    request_headers = {"Content-Type": "application/json"}
    if api_key:
        request_headers["Authorization"] = f"Bearer {api_key}"
    if headers:
        request_headers.update(headers)
    last_exc: OSError | None = None
    for attempt in range(attempts):
        request = urllib.request.Request(
            CORE_BASE_URL + path, data=body, headers=request_headers, method=method,
        )
        try:
            with urllib.request.urlopen(request, timeout=10) as response:
                return response.status, response.read().decode("utf-8")
        except urllib.error.HTTPError as exc:
            return exc.code, exc.read().decode("utf-8")
        except OSError as exc:
            last_exc = exc
            time.sleep(0.5)
    raise last_exc if last_exc is not None else TimeoutError("no http attempt made")


def _wait_for(predicate, timeout_s: float, what: str):
    deadline = time.monotonic() + timeout_s
    while time.monotonic() < deadline:
        result = predicate()
        if result:
            return result
        time.sleep(0.5)
    raise TimeoutError(f"{what} not ready within {timeout_s}s")


def _pg_isready() -> bool:
    # L-013: a freshly (re)created postgres needs a readiness loop, not a sleep.
    return kiri_compose("exec", "-T", "postgres", "pg_isready",
                        "-U", "pricehub", "-d", "pricehub").returncode == 0


SEED_SQL = """
DO $$
DECLARE
  v_user UUID; v_ws UUID; v_project UUID; v_plan UUID; v_pv UUID;
BEGIN
  SELECT id INTO v_user FROM users WHERE google_sub = 'e2e-pricehub-04-04';
  IF v_user IS NULL THEN
    INSERT INTO users (google_sub, email, email_verified)
    VALUES ('e2e-pricehub-04-04', 'e2e@pricehub.test', true) RETURNING id INTO v_user;
  END IF;
  SELECT id INTO v_ws FROM workspaces WHERE id = '00000000-0000-0000-0000-00000000e2e2';
  IF v_ws IS NULL THEN
    INSERT INTO workspaces (id, name, created_by)
    VALUES ('00000000-0000-0000-0000-00000000e2e2', 'e2e-ws-04-04', v_user)
    RETURNING id INTO v_ws;
  END IF;
  SELECT id INTO v_plan FROM plans WHERE code = 'e2e-plan-04-04';
  IF v_plan IS NULL THEN
    INSERT INTO plans (code) VALUES ('e2e-plan-04-04') RETURNING id INTO v_plan;
  END IF;
  SELECT id INTO v_pv FROM plan_versions WHERE plan_id = v_plan AND version = 1;
  IF v_pv IS NULL THEN
    INSERT INTO plan_versions (plan_id, version, amount_minor, currency, trial_days,
      feeds_scope, rate_limit_requests, rate_limit_window_seconds)
    VALUES (v_plan, 1, 750000, 'VND', 0, 'all', 6000, 3600) RETURNING id INTO v_pv;
  END IF;
  UPDATE plans SET current_version_id = v_pv WHERE id = v_plan;
  INSERT INTO subscriptions (workspace_id, plan_id, plan_version_id, status, current_period_end)
  VALUES (v_ws, v_plan, v_pv, 'active', now() + interval '7 days')
  ON CONFLICT (workspace_id) DO UPDATE SET status = 'active',
    current_period_end = now() + interval '7 days',
    plan_id = EXCLUDED.plan_id, plan_version_id = EXCLUDED.plan_version_id;
  INSERT INTO entitlements (workspace_id, feed_id, capability, region)
  VALUES (v_ws, '*', 'quotes', 'VN')
  ON CONFLICT (workspace_id, feed_id, capability, region) DO UPDATE SET revoked_at = NULL;
  SELECT id INTO v_project FROM projects WHERE workspace_id = v_ws AND name = 'e2e-proj-04-04';
  IF v_project IS NULL THEN
    INSERT INTO projects (workspace_id, name) VALUES (v_ws, 'e2e-proj-04-04')
    RETURNING id INTO v_project;
  END IF;
  INSERT INTO api_keys (project_id, workspace_id, keyid, secret_hash, prefix, label)
  VALUES (v_project, v_ws, '%(keyid)s', '%(secret_hash)s', 'ph_%(keyid)s', 'e2e-04-04')
  ON CONFLICT (keyid) DO UPDATE SET secret_hash = EXCLUDED.secret_hash, revoked_at = NULL,
    project_id = EXCLUDED.project_id, workspace_id = EXCLUDED.workspace_id;
END $$;

-- route_states pre-registration (04-01): the feed must exist before the first
-- batch; instance matches the collector config so generation stays 1.
INSERT INTO route_states (feed_id, source_instance_id, generation, active_since)
VALUES ('%(feed_id)s', '%(instance_id)s', 1, now())
ON CONFLICT (feed_id) DO UPDATE SET source_instance_id = '%(instance_id)s',
  generation = 1, active_since = now();
"""


@pytest.fixture(scope="module")
def stack(tmp_path_factory):
    global _OVERRIDE
    tmp = tmp_path_factory.mktemp("ph0404-e2e")
    override = tmp / "compose-override.yml"
    # Runtime-only compose override: publish postgres for the host-side core.
    # Written to a temp dir so no repo file outside collector/ is touched.
    override.write_text(
        "services:\n"
        "  postgres:\n"
        "    ports:\n"
        f"      - \"127.0.0.1:{PG_HOST_PORT}:5432\"\n",
        encoding="utf-8",
    )
    _OVERRIDE = override

    core_log = tmp / "core.log"

    # The compose core-api is the Phase-2 scaffold stub (sleep infinity): it
    # cannot serve HTTP and it holds host port 8080. Remove it; the real core
    # runs as a host process instead. Restored in teardown.
    kiri_compose("rm", "-sf", "core-api")
    up = kiri_compose("up", "-d", "postgres")
    assert up.returncode == 0, up.stderr + up.stdout

    assert _wait_for(_pg_isready, 60, "postgres (pg_isready)")

    binary = tmp / "core-e2e.exe"
    build = subprocess.run(
        ["go", "build", "-o", str(binary), "./cmd/core"],
        cwd=GO_CORE_DIR, capture_output=True, text=True, timeout=300,
    )
    assert build.returncode == 0, build.stderr

    # Migrations run inside the binary at startup; /healthz only after that.
    env = os.environ | {
        "POSTGRES_DSN": (
            f"postgres://pricehub:pricehub-dev-only@127.0.0.1:{PG_HOST_PORT}"
            "/pricehub?sslmode=disable"
        ),
        "GOOGLE_CLIENT_ID": "e2e-placeholder",
        "GOOGLE_CLIENT_SECRET": "e2e-placeholder",
        "OAUTH_REDIRECT_URL": "http://127.0.0.1:8080/v1/auth/callback",
        "OAUTH_STATE_KEY": "e2e-state-key-0123456789abcdef0123456789abcdef",
        "INGEST_SHARED_SECRET": INGEST_SECRET,
        "LOG_LEVEL": "warn",
    }
    core_proc = None
    try:
        with core_log.open("w", encoding="utf-8") as log:
            core_proc = subprocess.Popen(
                [str(binary)], cwd=GO_CORE_DIR, env=env,
                stdout=log, stderr=subprocess.STDOUT,
                creationflags=getattr(subprocess, "CREATE_NEW_PROCESS_GROUP", 0),
            )

        def healthy():
            try:
                status, raw = _http_json("/healthz")
                return status == 200 and "live" in raw
            except OSError:
                return False

        _wait_for(healthy, 60, "core /healthz")

        seed = kiri_compose(
            "exec", "-T", "postgres", "psql", "-U", "pricehub", "-d", "pricehub",
            "-v", "ON_ERROR_STOP=1",
            input=SEED_SQL % {
                "keyid": API_KEYID,
                "secret_hash": hashlib.sha256(API_SECRET.encode()).hexdigest(),
                "feed_id": FEED_ID,
                "instance_id": INSTANCE_ID,
            },
        )
        assert seed.returncode == 0, seed.stderr + seed.stdout

        yield {"core_log": core_log, "tmp": tmp}
    finally:
        if core_proc is not None and core_proc.poll() is None:
            _stop_process(core_proc)
        # Restore the compose stack shape: core-api back Up, postgres healthy.
        # The D-010 end-state check (`kiri compose ps` healthy at test end)
        # runs HERE, after the restore: no in-module test can see post-teardown
        # state.
        kiri_compose("up", "-d", "core-api")
        ps = kiri_compose("ps")
        assert ps.returncode == 0, ps.stderr
        assert "pricehub-postgres-1" in ps.stdout and "healthy" in ps.stdout
        assert "pricehub-core-api-1" in ps.stdout, ps.stdout


def _stop_process(proc: subprocess.Popen) -> None:
    # Graceful first (SIGBREAK arrives as a real signal on Windows), then hard.
    try:
        proc.send_signal(signal.CTRL_BREAK_EVENT)
        proc.wait(timeout=5)
        return
    except (OSError, subprocess.TimeoutExpired):
        pass
    proc.terminate()
    try:
        proc.wait(timeout=5)
    except subprocess.TimeoutExpired:
        proc.kill()


@pytest.fixture(scope="module")
def collector(stack, tmp_path_factory):
    """Starts the collector subprocess (MockAdapter + real transport) once."""
    log_path = tmp_path_factory.mktemp("collector") / "collector.log"
    proc = subprocess.Popen(
        [sys.executable, "-m", "collector.main", "--config", str(FEED_YAML),
         "--log-level", "info"],
        cwd=COLLECTOR_DIR, env=os.environ | {
            "PRICEHUB_INGEST_URL": CORE_BASE_URL,
            "PRICEHUB_INGEST_SECRET": INGEST_SECRET,
        },
        stdout=log_path.open("w", encoding="utf-8"), stderr=subprocess.STDOUT,
        creationflags=getattr(subprocess, "CREATE_NEW_PROCESS_GROUP", 0),
    )
    try:
        yield proc
    finally:
        if proc.poll() is None:
            _stop_process(proc)
        # Teardown must shut the collector down cleanly: the process ends by
        # itself after the signal (no kill needed on the happy path).
        assert proc.poll() is not None, "collector did not shut down"


def _quotes(symbols: str):
    return _http_json(
        f"/v1/quotes/latest?feed_id={FEED_ID}&symbols={symbols}", api_key=API_KEY,
    )


def _wait_for_quotes(symbols_needed: tuple[str, ...], timeout_s: float = 30):
    needed = set(symbols_needed)

    def check():
        status, raw = _quotes(",".join(symbols_needed))
        if status != 200:
            return None
        payload = json.loads(raw)
        served = {entry.get("symbol") for entry in payload.get("data") or []}
        return raw if needed <= served else None

    return _wait_for(check, timeout_s, "quotes in cache")


def test_01_wrong_secret_rejected_and_no_quote_served(stack):
    """L-005 negative control: wrong shared secret -> ingest 401, no quote."""
    wrong_batch = {
        "v": 1, "feed_id": FEED_ID, "source_instance_id": "src_wrong",
        "generation": 1, "observed_at": "2026-11-16T16:00:00.000Z",
        "quotes": [
            {"symbol": "XAUUSD", "source_symbol": "XAUUSDm",
             "bid": "3021.120", "ask": "3021.340"},
        ],
    }
    status, raw = _http_json(
        "/ingest/v1/batch", method="POST",
        body=json.dumps(wrong_batch).encode("utf-8"),
        headers={"X-Ingest-Secret": "definitely-wrong"},
    )
    assert status == 401
    envelope = json.loads(raw)
    assert envelope["data"] is None
    assert envelope["errors"][0]["code"] == "unauthenticated"

    # And nothing was served: the cache has no quotes for this feed.
    status, raw = _quotes("XAUUSD,BTCUSD")
    assert status == 200
    payload = json.loads(raw)
    assert payload["data"] == []
    assert {e["details"]["symbol"] for e in payload["errors"]} == {"XAUUSD", "BTCUSD"}
    assert {e["code"] for e in payload["errors"]} == {"symbol_not_found"}


def test_02_quote_flow_serves_section_14_payload(collector):
    """AC-5 verbatim: 200 with the section 14 payload; partial success for an
    unknown symbol; decimal strings proven on the RAW wire body."""
    raw = _wait_for_quotes(("XAUUSD", "BTCUSD"))

    # The decimal-string rule on the RAW response body (no float prices).
    assert not BARE_FLOAT_RE.search(raw), "bare float price on the wire"
    assert DECIMAL_STRING_RE.search(raw), "prices are not decimal strings"

    payload = json.loads(raw)
    assert payload["errors"] == []
    assert payload["meta"]["request_id"]

    entries = {entry["symbol"]: entry for entry in payload["data"]}
    assert set(entries) == {"XAUUSD", "BTCUSD"}
    for symbol, entry in entries.items():
        assert entry["provider_id"] == "exness"
        assert entry["feed_id"] == FEED_ID
        assert entry["instrument_id"] == f"ins_{symbol.lower()}_001"
        assert entry["source_symbol"] == symbol + "m"
        quote = entry["quote"]
        for field in ("bid", "ask", "mid", "spread"):
            assert isinstance(quote[field], str), field
            assert re.match(r"^[0-9]+(\.[0-9]+)?$", quote[field]), quote[field]
        assert quote["last"] is None  # the collector supplied none
        timestamps = entry["timestamps"]
        assert set(timestamps) >= {"source_time_utc", "observed_at", "received_at"}
        assert all(timestamps[k] for k in ("source_time_utc", "observed_at", "received_at"))
        age = entry["age_ms"]
        assert isinstance(age["observation"], int)
        assert isinstance(age["source_time"], int)
        assert age["source_time"] >= 0
        assert entry["capture_mode"] == "mt5_polling"
        assert entry["route"]["source_instance_id"] == INSTANCE_ID
        assert entry["route"]["generation"] == 1
        assert entry["quality_flags"] == []
        assert entry["status"]["collector"] == "connected"
        assert entry["status"]["quote"] == "available"

    # Unknown symbol: partial success, one errors[] entry with details.symbol.
    status, raw_partial = _quotes("XAUUSD,BTCUSD,VNMUSD")
    assert status == 200
    partial = json.loads(raw_partial)
    assert {e["symbol"] for e in partial["data"]} == {"XAUUSD", "BTCUSD"}
    assert len(partial["errors"]) == 1
    error = partial["errors"][0]
    assert error["code"] == "symbol_not_found"
    assert error["details"]["symbol"] == "VNMUSD"
    assert not BARE_FLOAT_RE.search(raw_partial)


def test_03_feed_status_shows_collector_connected(collector):
    """AC-5: GET /v1/feeds/{id}/status shows collector "connected" (section 7)."""
    assert collector.poll() is None, "collector must still be running"

    def connected():
        status, raw = _http_json(f"/v1/feeds/{FEED_ID}/status", api_key=API_KEY)
        if status != 200:
            return None
        object_ = json.loads(raw)["data"]["status"]
        return object_ if object_["collector"] == "connected" else None

    object_ = _wait_for(connected, 15, "collector connected in feed status")
    assert object_["quote"] == "available"
    assert object_["route_generation"] == 1
    assert object_["source_instance_id"] == INSTANCE_ID
    assert object_["session_calendar"] == "open"
    assert object_["stale_threshold_ms"] == 5000


def test_04_version_rejection_is_a_hard_failure(stack):
    """The transport treats a 4xx version rejection as a hard config error:
    never retried (exactly one request hits the gateway)."""
    seen = []

    def fake_urlopen(request, timeout=None):
        seen.append(request)
        body = json.dumps({
            "data": None,
            "errors": [{"code": "invalid_parameter",
                        "message": "Unsupported batch version.",
                        "details": {"supported": [0, 1]}}],
        }).encode("utf-8")
        raise urllib.error.HTTPError(
            request.full_url, 400, "Unsupported batch version.", {}, io.BytesIO(body),
        )

    transport = IngestTransport(
        TransportConfig(base_url=CORE_BASE_URL, secret=INGEST_SECRET),
        urlopen=fake_urlopen,
        sleep=lambda s: None,
    )
    batch = {"v": 99, "feed_id": FEED_ID, "source_instance_id": INSTANCE_ID,
             "generation": 1, "observed_at": "2026-11-16T16:00:00.000Z",
             "quotes": []}
    with pytest.raises(TransportVersionError):
        transport.post(batch)
    assert len(seen) == 1  # hard failure: exactly one attempt, no retry loop
