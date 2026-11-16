"""Versioned feed-config schema with cross-field validation (AC-1).

The schema is versioned because the collector and core never require lockstep
deploys: a config written for an older schema must be rejected loudly, not
silently reinterpreted. Cross-field rules come from PLANNING.md line 149 via
CONTRACT.md section 7: a legal-but-flapping config (stale window shorter than
the poll interval, or TTL shorter than the stale window) is rejected at
validation, never at 3 AM.
"""

from __future__ import annotations

from dataclasses import dataclass
from pathlib import Path
from typing import Any

import yaml

SUPPORTED_CONFIG_VERSION = 1

# Machine-readable validation codes: operators branch on the code, not the
# message text (CONTRACT.md section 2 rule applied to config errors).
MISSING_FIELD = "missing_field"
INVALID_FIELD = "invalid_field"
UNSUPPORTED_SCHEMA_VERSION = "unsupported_schema_version"
STALE_BELOW_POLL = "stale_threshold_below_poll_interval"
TTL_BELOW_STALE = "ttl_below_stale_threshold"


class ConfigError(Exception):
    """A feed config that must not run, with a stable machine-readable code."""

    def __init__(self, code: str, message: str) -> None:
        self.code = code
        super().__init__(f"{code}: {message}")


@dataclass(frozen=True)
class FeedConfig:
    """One feed's pinned operating parameters (CONTRACT.md section 7)."""

    version: int
    feed_id: str
    source_instance_id: str
    poll_interval_ms: int
    stale_threshold_ms: int
    ttl_ms: int
    symbols: tuple[str, ...]
    session_calendar: str


def _require_str(raw: dict[str, Any], name: str) -> str:
    if name not in raw:
        raise ConfigError(MISSING_FIELD, f"required field {name!r} is absent")
    value = raw[name]
    if not isinstance(value, str) or not value.strip():
        raise ConfigError(INVALID_FIELD, f"field {name!r} must be a non-empty string")
    return value


def _require_int(raw: dict[str, Any], name: str) -> int:
    if name not in raw:
        raise ConfigError(MISSING_FIELD, f"required field {name!r} is absent")
    value = raw[name]
    # bool is an int subclass in Python; a true/false interval is nonsense.
    if type(value) is not int or value <= 0:
        raise ConfigError(INVALID_FIELD, f"field {name!r} must be a positive integer")
    return value


def load_config(path: str | Path) -> FeedConfig:
    """Load and validate one feed YAML file; raises ConfigError on any violation."""
    raw = yaml.safe_load(Path(path).read_text(encoding="utf-8"))
    if not isinstance(raw, dict):
        raise ConfigError(INVALID_FIELD, "config root must be a mapping")

    version = raw.get("version")
    if type(version) is not int:
        raise ConfigError(
            UNSUPPORTED_SCHEMA_VERSION,
            f"field 'version' must be the schema version integer, got {version!r}",
        )
    if version != SUPPORTED_CONFIG_VERSION:
        raise ConfigError(
            UNSUPPORTED_SCHEMA_VERSION,
            f"config version {version} unsupported (supported: {SUPPORTED_CONFIG_VERSION})",
        )

    symbols_raw = raw.get("symbols")
    if "symbols" not in raw:
        raise ConfigError(MISSING_FIELD, "required field 'symbols' is absent")
    if not isinstance(symbols_raw, list) or not symbols_raw:
        raise ConfigError(INVALID_FIELD, "field 'symbols' must be a non-empty list")
    for sym in symbols_raw:
        if not isinstance(sym, str) or not sym.strip():
            raise ConfigError(INVALID_FIELD, "each entry of 'symbols' must be a non-empty string")
    if len(set(symbols_raw)) != len(symbols_raw):
        raise ConfigError(INVALID_FIELD, "field 'symbols' must not contain duplicates")
    symbols = tuple(symbols_raw)

    config = FeedConfig(
        version=version,
        feed_id=_require_str(raw, "feed_id"),
        source_instance_id=_require_str(raw, "source_instance_id"),
        poll_interval_ms=_require_int(raw, "poll_interval_ms"),
        stale_threshold_ms=_require_int(raw, "stale_threshold_ms"),
        ttl_ms=_require_int(raw, "ttl_ms"),
        symbols=symbols,
        session_calendar=_require_str(raw, "session_calendar"),
    )

    # Cross-field rules (AC-1): legal-but-flapping configs never load.
    if config.stale_threshold_ms < config.poll_interval_ms:
        raise ConfigError(
            STALE_BELOW_POLL,
            f"stale_threshold_ms ({config.stale_threshold_ms}) must be >= "
            f"poll_interval_ms ({config.poll_interval_ms})",
        )
    if config.ttl_ms < config.stale_threshold_ms:
        raise ConfigError(
            TTL_BELOW_STALE,
            f"ttl_ms ({config.ttl_ms}) must be >= stale_threshold_ms "
            f"({config.stale_threshold_ms})",
        )
    return config
