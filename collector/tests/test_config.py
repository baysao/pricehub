"""AC-1: feed-config schema with cross-field validation."""

from pathlib import Path

import pytest

from collector.config import (
    INVALID_FIELD,
    MISSING_FIELD,
    STALE_BELOW_POLL,
    SUPPORTED_CONFIG_VERSION,
    TTL_BELOW_STALE,
    UNSUPPORTED_SCHEMA_VERSION,
    ConfigError,
    FeedConfig,
    load_config,
)

VALID = {
    "version": SUPPORTED_CONFIG_VERSION,
    "feed_id": "feed_exness_mt5_a",
    "source_instance_id": "src_e2e_7f21",
    "poll_interval_ms": 1000,
    "stale_threshold_ms": 5000,
    "ttl_ms": 30000,
    "symbols": ["XAUUSD", "BTCUSD"],
    "session_calendar": "open",
}


def write_yaml(tmp_path, overrides):
    raw = {**VALID, **overrides}
    path = tmp_path / "feed.yaml"
    lines = []
    for key, value in raw.items():
        if isinstance(value, list):
            lines.append(f"{key}:")
            lines.extend(f"  - {item}" for item in value)
        elif isinstance(value, str):
            lines.append(f'{key}: "{value}"')
        else:
            lines.append(f"{key}: {value}")
    path.write_text("\n".join(lines) + "\n", encoding="utf-8")
    return path


def test_valid_config_loads_and_pins_fields(tmp_path):
    config = load_config(write_yaml(tmp_path, {}))
    assert isinstance(config, FeedConfig)
    assert config.version == SUPPORTED_CONFIG_VERSION
    assert config.feed_id == "feed_exness_mt5_a"
    assert config.source_instance_id == "src_e2e_7f21"
    assert config.poll_interval_ms == 1000
    assert config.stale_threshold_ms == 5000
    assert config.ttl_ms == 30000
    assert config.symbols == ("XAUUSD", "BTCUSD")
    assert config.session_calendar == "open"


def test_stale_threshold_below_poll_interval_rejected(tmp_path):
    path = write_yaml(tmp_path, {"poll_interval_ms": 1000, "stale_threshold_ms": 999})
    with pytest.raises(ConfigError) as excinfo:
        load_config(path)
    assert excinfo.value.code == STALE_BELOW_POLL


def test_ttl_below_stale_threshold_rejected(tmp_path):
    path = write_yaml(tmp_path, {"stale_threshold_ms": 5000, "ttl_ms": 4999})
    with pytest.raises(ConfigError) as excinfo:
        load_config(path)
    assert excinfo.value.code == TTL_BELOW_STALE


def test_equal_boundaries_are_legal(tmp_path):
    path = write_yaml(
        tmp_path,
        {"poll_interval_ms": 5000, "stale_threshold_ms": 5000, "ttl_ms": 5000},
    )
    config = load_config(path)
    assert config.ttl_ms == config.stale_threshold_ms == config.poll_interval_ms


def test_unsupported_schema_version_rejected(tmp_path):
    path = write_yaml(tmp_path, {"version": 99})
    with pytest.raises(ConfigError) as excinfo:
        load_config(path)
    assert excinfo.value.code == UNSUPPORTED_SCHEMA_VERSION


def test_missing_version_rejected(tmp_path):
    raw = {k: v for k, v in VALID.items() if k != "version"}
    path = tmp_path / "noversion.yaml"
    path.write_text(
        "\n".join(f"{k}: {v}" for k, v in raw.items()),
        encoding="utf-8",
    )
    with pytest.raises(ConfigError) as excinfo:
        load_config(path)
    assert excinfo.value.code == UNSUPPORTED_SCHEMA_VERSION


@pytest.mark.parametrize(
    "field_name",
    [
        "feed_id",
        "source_instance_id",
        "poll_interval_ms",
        "stale_threshold_ms",
        "ttl_ms",
        "symbols",
        "session_calendar",
    ],
)
def test_missing_field_rejected_with_named_code(tmp_path, field_name):
    overrides = {k: v for k, v in VALID.items() if k != field_name}
    path = tmp_path / "missing.yaml"
    lines = []
    for key, value in overrides.items():
        if isinstance(value, list):
            lines.append(f"{key}:")
            lines.extend(f"  - {item}" for item in value)
        else:
            lines.append(f"{key}: {value}")
    path.write_text("\n".join(lines) + "\n", encoding="utf-8")
    with pytest.raises(ConfigError) as excinfo:
        load_config(path)
    assert excinfo.value.code == MISSING_FIELD


def test_bool_is_not_a_valid_interval(tmp_path):
    path = write_yaml(tmp_path, {"poll_interval_ms": True})
    with pytest.raises(ConfigError) as excinfo:
        load_config(path)
    assert excinfo.value.code == INVALID_FIELD


def test_zero_interval_rejected(tmp_path):
    path = write_yaml(tmp_path, {"poll_interval_ms": 0})
    with pytest.raises(ConfigError) as excinfo:
        load_config(path)
    assert excinfo.value.code == INVALID_FIELD


def test_empty_symbols_rejected(tmp_path):
    path = write_yaml(tmp_path, {"symbols": []})
    with pytest.raises(ConfigError) as excinfo:
        load_config(path)
    assert excinfo.value.code == INVALID_FIELD


def test_duplicate_symbols_rejected(tmp_path):
    path = write_yaml(tmp_path, {"symbols": ["XAUUSD", "XAUUSD"]})
    with pytest.raises(ConfigError) as excinfo:
        load_config(path)
    assert excinfo.value.code == INVALID_FIELD


def test_non_mapping_root_rejected(tmp_path):
    path = tmp_path / "scalar.yaml"
    path.write_text("just a string\n", encoding="utf-8")
    with pytest.raises(ConfigError) as excinfo:
        load_config(path)
    assert excinfo.value.code == INVALID_FIELD


def test_feed_001_artifact_loads_and_pins_values():
    """AC-1: the shipped feed-001.yaml validates and pins the feed's parameters."""
    feed_yaml = Path(__file__).resolve().parents[1] / "config" / "feed-001.yaml"
    config = load_config(feed_yaml)
    assert config.feed_id == "feed_exness_mt5_a"
    assert config.symbols == ("XAUUSD", "BTCUSD")
    assert config.poll_interval_ms == 1000
    assert config.stale_threshold_ms == 5000  # pending Phase 0 gate-04
    assert config.ttl_ms >= config.stale_threshold_ms >= config.poll_interval_ms
    assert config.session_calendar == "open"
    assert config.version == SUPPORTED_CONFIG_VERSION
