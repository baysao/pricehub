#!/usr/bin/env bash
# pricehub developer CLI: the whole dev stack runs natively, no container engine.
#
# `dev` starts gaffa (https://github.com/oryon-dominik/interstellar-gaffa) on the
# repo Procfile. Each Procfile line calls `scripts/dev.sh _svc <name>`, which
# builds, runs and (with watch on) rebuilds/restarts one service, so the service
# table below stays the single source of truth:
#
#   db         pgsqlite (https://github.com/erans/pgsqlite, patched copy built
#              from vendor/pgsqlite): PostgreSQL wire protocol over the SQLite
#              file .dev/data/pricehub.db
#   core       Go API; DB_ENGINE=pgsqlite (go-core/cmd/core/pgsqlite.go)
#   dashboard  next dev (hot-reloads itself)
#   collector  Python, restarted on save
#   alertbot   Go, opt-in
#
# Production still runs PostgreSQL: the Dockerfiles and compose files are
# unchanged, and `app ...` / `prod ...` still need a container engine (Kiri or
# docker).
#
# Works on Linux and on Windows under Git Bash. Run `scripts/dev.sh help`.

set -euo pipefail

# ------------------------------------------------------------------ paths
ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
DEV_DIR="$ROOT/.dev"
BIN_DIR="$DEV_DIR/bin"
LOG_DIR="$DEV_DIR/logs"
PID_DIR="$DEV_DIR/pids"
DATA_DIR="$DEV_DIR/data"
SNAP_DIR="$DEV_DIR/snapshots"
PROCFILE="$ROOT/Procfile"
DEV_COMPOSE="$ROOT/docker-compose.yml"
PROD_COMPOSE="$ROOT/ops/compose/docker-compose.prod.yml"
PROD_PROJECT="pricehub-prod"

case "$(uname -s)" in
  MINGW*|MSYS*|CYGWIN*) ON_WINDOWS=1; EXE=".exe"; VENV_PY="$ROOT/collector/venv/Scripts/python.exe" ;;
  *)                    ON_WINDOWS=0; EXE="";     VENV_PY="$ROOT/collector/venv/bin/python" ;;
esac

ALL_SERVICES=(db core alertbot dashboard collector)
DEFAULT_DEV=(db core dashboard collector)

# ------------------------------------------------------------- output
if [ -t 1 ]; then
  C_RESET=$'\e[0m'; C_BLUE=$'\e[34m'; C_RED=$'\e[31m'; C_YELLOW=$'\e[33m'; C_DIM=$'\e[90m'
else
  C_RESET=; C_BLUE=; C_RED=; C_YELLOW=; C_DIM=
fi
step() { printf '%s==> %s%s\n' "$C_BLUE" "$*" "$C_RESET"; }
warn() { printf '%sWarning: %s%s\n' "$C_YELLOW" "$*" "$C_RESET" >&2; }
err()  { printf '%serror: %s%s\n' "$C_RED" "$*" "$C_RESET" >&2; }
die()  { err "$*"; exit 1; }
note() { printf '%s[%s] %s%s\n' "$C_DIM" "$1" "$2" "$C_RESET"; }

# ------------------------------------------------------------- database
# PGSQLITE_DB (relative to the repo root) and PGSQLITE_PORT may be set in .env.
# The port must match POSTGRES_DSN.
db_file() {
  local f="${PGSQLITE_DB:-.dev/data/pricehub.db}"
  case "$f" in /*|[A-Za-z]:*) echo "$f" ;; *) echo "$ROOT/$f" ;; esac
}
db_port() { echo "${PGSQLITE_PORT:-55432}"; }

# pgsqlite comes from the patched source in vendor/pgsqlite (fixes INSERT ...
# SELECT with a FROM after a newline, and RETURNING after a newline), built
# with cargo. PGSQLITE_BIN overrides; without the vendor tree, PATH is used.
PGSQLITE_SRC="$ROOT/vendor/pgsqlite"   # gitignored; clone it with PGSQLITE_CLONE
PGSQLITE_CLONE="git clone -b fix/insert-select-returning-timestamptz https://github.com/baysao/pgsqlite vendor/pgsqlite"
pgsqlite_bin() {
  if [ -n "${PGSQLITE_BIN:-}" ]; then echo "$PGSQLITE_BIN"
  elif [ -f "$PGSQLITE_SRC/Cargo.toml" ]; then echo "$PGSQLITE_SRC/target/release/pgsqlite$EXE"
  else command -v pgsqlite || true; fi
}
# Build the vendored pgsqlite when its binary is missing or older than the source.
pgsqlite_build() {
  [ -z "${PGSQLITE_BIN:-}" ] && [ -f "$PGSQLITE_SRC/Cargo.toml" ] || return 0
  local bin; bin="$(pgsqlite_bin)"
  if [ -x "$bin" ] && [ -z "$(find "$PGSQLITE_SRC/src" "$PGSQLITE_SRC/Cargo.toml" "$PGSQLITE_SRC/Cargo.lock" -newer "$bin" -print -quit)" ]; then
    return 0
  fi
  have cargo || die "[db] cargo not found: needed to build vendor/pgsqlite (https://rustup.rs)"
  note db "cargo build --release in vendor/pgsqlite (first build takes several minutes)"
  (cd "$PGSQLITE_SRC" && cargo build --release) || die "[db] pgsqlite build failed"
}
pgsqlite_ok() { local b; b="$(pgsqlite_bin)"; [ -n "$b" ] && [ -x "$b" ]; }

# Ingest rejects feeds missing from route_states (operator pre-registration,
# plan 04-01). In dev, register the collector's feed with its own instance id
# (generation stays 1), straight into the SQLite file once core has migrated.
# Existing rows are left alone.
COLLECTOR_CONFIG="$ROOT/collector/config/feed-001.yaml"
dev_register_feed() {
  local feed inst f
  feed="$(sed -n 's/^feed_id: *"\([^"]*\)".*/\1/p' "$COLLECTOR_CONFIG")"
  inst="$(sed -n 's/^source_instance_id: *"\([^"]*\)".*/\1/p' "$COLLECTOR_CONFIG")"
  [ -n "$feed" ] && [ -n "$inst" ] || { warn "[collector] feed_id/source_instance_id not found in $COLLECTOR_CONFIG"; return 0; }
  f="$(db_file)"; [ "$ON_WINDOWS" = 1 ] && have cygpath && f="$(cygpath -m "$f")"
  "$(python_bin)" - "$f" "$feed" "$inst" <<'PY' || warn "[collector] could not register feed; ingest will answer 400 Unknown feed"
import sqlite3, sys
db, feed, inst = sys.argv[1:4]
con = sqlite3.connect(db, timeout=10)
cur = con.execute("INSERT INTO route_states (feed_id, source_instance_id) VALUES (?, ?) ON CONFLICT (feed_id) DO NOTHING", (feed, inst))
con.commit()
print(f"[collector] feed {feed} " + ("registered (instance " + inst + ")" if cur.rowcount else "already registered"))
PY
}

# ------------------------------------------------------------- service table
# svc_dir     working directory (relative to repo root)
# svc_build   go build args (empty = nothing to compile)
# svc_cmd     command line to run
# svc_watch   dirs whose matching files trigger rebuild/restart (empty = no watch)
# svc_match   find(1) name patterns for svc_watch
# svc_port    port that must be free before start (0 = none)
svc_known() { case "$1" in db|core|alertbot|dashboard|collector) return 0 ;; *) return 1 ;; esac; }

svc_dir() {
  case "$1" in db) echo . ;; core|alertbot) echo go-core ;; dashboard) echo dashboard ;; collector) echo collector ;; esac
}
svc_build() {
  case "$1" in
    core)     echo "build -o $BIN_DIR/core$EXE ./cmd/core" ;;
    alertbot) echo "build -o $BIN_DIR/alertbot$EXE ./cmd/alertbot" ;;
    *)        echo "" ;;
  esac
}
svc_cmd() {
  case "$1" in
    db)        echo "$(pgsqlite_bin) --database $(db_file) --port $(db_port)" ;;
    core)      echo "$BIN_DIR/core$EXE" ;;
    alertbot)  echo "$BIN_DIR/alertbot$EXE" ;;
    dashboard) echo "node node_modules/next/dist/bin/next dev -p 3000" ;;
    collector) echo "$(python_bin) -m collector.main --config config/feed-001.yaml --log-level debug" ;;
  esac
}
svc_watch() {
  case "$1" in
    core)      echo "go-core" ;;
    alertbot)  echo "go-core/cmd/alertbot" ;;
    collector) echo "collector/collector collector/config" ;;
    *)         echo "" ;;
  esac
}
svc_match() {
  case "$1" in
    core)      echo "*.go *.sql go.mod go.sum" ;;
    alertbot)  echo "*.go" ;;
    collector) echo "*.py *.yaml" ;;
    *)         echo "" ;;
  esac
}
svc_port() { case "$1" in db) db_port ;; core) echo 8080 ;; dashboard) echo 3000 ;; *) echo 0 ;; esac; }

# ------------------------------------------------------------- helpers
have() { command -v "$1" >/dev/null 2>&1; }

python_bin() {
  if [ -x "$VENV_PY" ]; then echo "$VENV_PY"; return; fi
  for c in python3 python; do have "$c" && { command -v "$c"; return; }; done
  die "python not found; run: scripts/dev.sh setup"
}

# Container engine, only for `app`, `prod` and the compose lint.
# Kiri on the Windows dev box (D-008); plain docker elsewhere.
# Override: PRICEHUB_ENGINE="docker --context kiri"
ENGINE=()
engine_try() {
  if [ ${#ENGINE[@]} -gt 0 ]; then return 0; fi
  if [ -n "${PRICEHUB_ENGINE:-}" ]; then read -r -a ENGINE <<<"$PRICEHUB_ENGINE"
  elif have kiri; then ENGINE=(kiri)
  elif have docker && docker context inspect kiri >/dev/null 2>&1; then ENGINE=(docker --context kiri)
  elif have docker; then ENGINE=(docker)
  else return 1; fi
}
engine()       { engine_try || die "no container engine found (kiri or docker); dev mode does not need one"; }
compose()      { engine; (cd "$ROOT" && "${ENGINE[@]}" compose -f "$DEV_COMPOSE" "$@"); }
compose_prod() { engine; (cd "$ROOT" && "${ENGINE[@]}" compose -p "$PROD_PROJECT" -f "$PROD_COMPOSE" "$@"); }

# .env -> environment. Values already set in the shell win. Parsed by hand
# (not sourced) so DSNs with ? and & need no quoting.
load_env() {
  local f="$ROOT/.env"
  if [ ! -f "$f" ]; then
    [ -f "$ROOT/.env.example" ] || return 0
    cp "$ROOT/.env.example" "$f"
    warn ".env was missing; created it from .env.example (dev placeholders)."
  fi
  local line k v
  while IFS= read -r line || [ -n "$line" ]; do
    line="${line%$'\r'}"
    case "$line" in ''|'#'*) continue ;; *=*) ;; *) continue ;; esac
    k="${line%%=*}"; v="${line#*=}"
    k="${k//[[:space:]]/}"
    v="${v#\"}"; v="${v%\"}"; v="${v#\'}"; v="${v%\'}"
    [[ "$k" =~ ^[A-Za-z_][A-Za-z0-9_]*$ ]] || continue
    if [ -z "${!k:-}" ]; then export "$k=$v"; fi
  done <"$f"
  export DB_ENGINE="${DB_ENGINE:-pgsqlite}"
}

port_busy() {
  local p="$1"
  [ "$p" -gt 0 ] || return 1
  (exec 3<>"/dev/tcp/127.0.0.1/$p") 2>/dev/null
}

wait_port() {
  local p="$1" secs="${2:-30}" i
  for ((i = 0; i < secs * 2; i++)); do port_busy "$p" && return 0; sleep 0.5; done
  return 1
}

ensure_dirs() { mkdir -p "$BIN_DIR" "$LOG_DIR" "$PID_DIR" "$DATA_DIR"; }

# Resolve service args: none -> default list, "all" -> every service.
# Sets the global array NAMES.
resolve_names() {
  local default_name="$1"; shift
  NAMES=()
  local a
  for a in "$@"; do
    case "$a" in -*) continue ;; all) NAMES=("${ALL_SERVICES[@]}"); return ;; esac
    svc_known "$a" || die "unknown service '$a' (known: ${ALL_SERVICES[*]})"
    NAMES+=("$a")
  done
  if [ ${#NAMES[@]} -eq 0 ]; then
    local -n def="$default_name"
    NAMES=("${def[@]}")
  fi
}

has_flag() { local f="$1"; shift; local a; for a in "$@"; do [ "$a" = "$f" ] && return 0; done; return 1; }

# confirm <question> [args...]: true on --yes in args or a typed "yes".
confirm() {
  local q="$1"; shift
  has_flag --yes "$@" && return 0
  local ans; read -r -p "$q Type \"yes\" to continue: " ans
  [ "$ans" = yes ]
}

# ----------------------------------------------------- process tracking
# <svc>.pid  the service process; <svc>.svc  its `_svc` wrapper (under gaffa)
pid_file() { echo "$PID_DIR/$1.pid"; }
wrapper_file() { echo "$PID_DIR/$1.svc"; }

alive_pid() {
  local f="$1"
  [ -f "$f" ] || return 1
  local pid; pid="$(cat "$f")"
  if kill -0 "$pid" 2>/dev/null; then echo "$pid"; return 0; fi
  rm -f "$f"; return 1
}
svc_pid() { alive_pid "$(pid_file "$1")"; }

kill_tree() {
  local pid="$1"
  if [ "$ON_WINDOWS" = 1 ] && [ -r "/proc/$pid/winpid" ]; then
    # native Windows children (node, go binaries, pgsqlite) are invisible to MSYS kill
    taskkill //PID "$(cat "/proc/$pid/winpid")" //T //F >/dev/null 2>&1 || true
  fi
  # the service runs in its own process group on Linux (setsid)
  kill -TERM -- "-$pid" 2>/dev/null || kill -TERM "$pid" 2>/dev/null || true
  local i
  for i in 1 2 3 4 5 6 7 8 9 10; do kill -0 "$pid" 2>/dev/null || return 0; sleep 0.2; done
  kill -KILL -- "-$pid" 2>/dev/null || kill -KILL "$pid" 2>/dev/null || true
}

svc_stop() {
  local pid
  if pid="$(svc_pid "$1")"; then kill_tree "$pid"; note "$1" "stopped (pid $pid)"; fi
  rm -f "$(pid_file "$1")"
}

# The running `dev`/`run` session (the bash that runs gaffa), if any.
session_file() { echo "$PID_DIR/dev.session"; }
dev_session_pid() { alive_pid "$(session_file)"; }

# Stop a service and its `_svc` wrapper (a wrapper left alive would restart it).
svc_stop_all() {
  local pid
  if pid="$(alive_pid "$(wrapper_file "$1")")"; then kill_tree "$pid"; fi
  rm -f "$(wrapper_file "$1")"
  svc_stop "$1"
}

# Start the service in the background; output goes to this process's stdout
# (gaffa prefixes and logs it).
svc_start() {
  local name="$1" port; port="$(svc_port "$name")"
  if port_busy "$port"; then
    warn "[$name] port $port is already in use. Not started."
    [ "$name" = db ] && warn "[db] an old postgres container? stop it: kiri compose down (or docker compose down)"
    return 1
  fi
  if [ "$name" = alertbot ]; then
    export ALERT_HEALTH_URLS="${ALERT_HEALTH_URLS:-http://127.0.0.1:8080/healthz,http://127.0.0.1:8080/readyz}"
  fi
  local cmd; cmd="$(svc_cmd "$name")"
  # shellcheck disable=SC2086 # cmd is a word list by design
  if have setsid && [ "$ON_WINDOWS" = 0 ]; then
    (cd "$ROOT/$(svc_dir "$name")" && exec setsid $cmd) </dev/null &
  else
    (cd "$ROOT/$(svc_dir "$name")" && exec $cmd) </dev/null &
  fi
  local pid=$!
  echo "$pid" >"$(pid_file "$name")"
  note "$name" "started (pid $pid)"
}

svc_compile() {
  local name="$1" args; args="$(svc_build "$name")"
  [ -n "$args" ] || return 0
  local start out rc=0; start=$(date +%s%N 2>/dev/null || date +%s)
  # shellcheck disable=SC2086
  out="$(cd "$ROOT/$(svc_dir "$name")" && go $args 2>&1)" || rc=$?
  if [ $rc -eq 0 ]; then
    local end; end=$(date +%s%N 2>/dev/null || date +%s)
    note "$name" "built in $(( (end - start) / 1000000 )) ms"
    return 0
  fi
  printf '%s[%s] BUILD FAILED (exit %s): previous binary keeps running%s\n' "$C_RED" "$name" "$rc" "$C_RESET"
  printf '%s\n' "$out" | sed "s/^/[$name] /"
  return 1
}

stamp_file() { echo "$DEV_DIR/$1.stamp"; }

# True when a watched file is newer than the last build stamp.
svc_changed() {
  local name="$1" dirs pats; dirs="$(svc_watch "$name")"; pats="$(svc_match "$name")"
  [ -n "$dirs" ] || return 1
  local stamp; stamp="$(stamp_file "$name")"
  [ -f "$stamp" ] || { touch "$stamp"; return 1; }
  local expr=() p d paths=()
  for p in $pats; do [ ${#expr[@]} -gt 0 ] && expr+=(-o); expr+=(-name "$p"); done
  for d in $dirs; do paths+=("$ROOT/$d"); done
  [ -n "$(find "${paths[@]}" -type f \( "${expr[@]}" \) -newer "$stamp" -print -quit 2>/dev/null)" ]
}

restart_svc() {
  local n="$1"
  touch "$(stamp_file "$n")"
  svc_compile "$n" || return 0
  svc_stop "$n"; sleep 0.2; svc_start "$n" || true
}

# ------------------------------------------------------------ commands

# _svc <name>: one service in the foreground, called from the Procfile.
# Builds, starts, and with PRICEHUB_WATCH=1 rebuilds/restarts on change.
# A service with nothing to watch ends the wrapper when it exits, so gaffa
# shows it as stopped.
cmd_svc() {
  local name="${1:-}"
  svc_known "$name" || die "_svc: unknown service '$name' (known: ${ALL_SERVICES[*]})"
  ensure_dirs; load_env
  if [ "$name" = db ]; then
    pgsqlite_build
    pgsqlite_ok || die "[db] pgsqlite not found. From the repo root: $PGSQLITE_CLONE"
    [ -f "$PGSQLITE_SRC/Cargo.toml" ] || [ -n "${PGSQLITE_BIN:-}" ] || warn "[db] using pgsqlite from PATH; upstream releases (v0.0.22) cannot run core's migrations. Use: $PGSQLITE_CLONE"
  fi
  if [ "$name" = core ] && [ "$DB_ENGINE" = pgsqlite ]; then
    note core "waiting for db on port $(db_port)"
    wait_port "$(db_port)" 60 || die "[core] db not reachable on port $(db_port) after 60 s"
  fi
  if [ "$name" = collector ] && [ "$DB_ENGINE" = pgsqlite ]; then
    note collector "waiting for core on port 8080"
    wait_port 8080 120 || die "[collector] core not reachable on port 8080 after 120 s"
    dev_register_feed
  fi

  svc_stop "$name"   # leftover from a crashed run
  echo $$ >"$(wrapper_file "$name")"
  trap 'exit 0' INT TERM
  trap 'svc_stop "$name"; rm -f "$(wrapper_file "$name")"' EXIT

  touch "$(stamp_file "$name")"
  if svc_compile "$name"; then svc_start "$name" || true; fi

  local watch="${PRICEHUB_WATCH:-1}" reported=0
  [ -n "$(svc_watch "$name")" ] || watch=0
  while true; do
    sleep 1
    if [ "$reported" = 0 ] && ! svc_pid "$name" >/dev/null; then
      [ "$watch" = 1 ] || { err "[$name] exited"; exit 1; }
      reported=1
      printf '%s[%s] exited; waiting for a change%s\n' "$C_RED" "$name" "$C_RESET"
    fi
    if [ "$watch" = 1 ] && svc_changed "$name"; then
      sleep 0.3   # debounce editor multi-writes
      note "$name" "change detected"
      restart_svc "$name"; reported=0
    fi
  done
}

cmd_dev() {
  local watch="$1"; shift
  have gaffa || die "gaffa not found: cargo binstall gaffa (or cargo install gaffa)"
  [ -f "$PROCFILE" ] || die "no Procfile at $PROCFILE"
  ensure_dirs
  resolve_names DEFAULT_DEV "$@"
  local old
  if old="$(dev_session_pid)"; then die "dev is already running (pid $old): scripts/dev.sh stop first"; fi
  echo $$ >"$(session_file)"
  # Procfile lines start with `bash`: make it this bash, not WSL's or another one.
  PATH="$(dirname "$BASH"):$PATH"; export PATH
  local args=(run "${NAMES[@]}" --procfile "$PROCFILE" --log-file "$LOG_DIR/gaffa.log")
  local mode="watching for changes"; [ "$watch" = 1 ] || mode="no watch"
  if has_flag -i "$@" || has_flag --interactive "$@"; then
    args+=(--interactive)
    mode="$mode, interactive: start|s|r <name>, q quits"
  fi
  export PRICEHUB_WATCH="$watch"
  step "gaffa: ${NAMES[*]} ($mode). Ctrl+C stops all. Log: .dev/logs/gaffa-<date>_NNN.log"
  local rc=0
  trap ':' INT   # a handler, not an ignore: gaffa must still receive Ctrl+C
  (cd "$ROOT" && gaffa "${args[@]}") || rc=$?
  trap - INT
  # Whatever gaffa left behind, but only while this is still the current
  # session: once a newer `dev` has started, the pid files are its own.
  if [ "$(cat "$(session_file)" 2>/dev/null)" = "$$" ]; then
    local n
    for n in "${NAMES[@]}"; do svc_stop_all "$n"; done
    rm -f "$(session_file)"
  fi
  return $rc
}

cmd_db() {
  local sub="${1:-info}"; shift || true
  local f; f="$(db_file)"
  local snap
  case "$sub" in
    info|path)
      echo "file:   $f"
      if [ -f "$f" ]; then echo "size:   $(( $(wc -c <"$f") / 1024 )) KiB"; else echo "size:   (not created yet; the first dev start creates it)"; fi
      if port_busy "$(db_port)"; then echo "server: listening on $(db_port)"; else echo "server: stopped"; fi
      echo "dsn:    ${POSTGRES_DSN:-unset}"
      ;;
    shell|psql)
      if have psql; then psql "$POSTGRES_DSN"
      elif have sqlite3; then warn "psql not found; opening the SQLite file directly"; sqlite3 "$f"
      else die "need psql (talks to pgsqlite) or sqlite3 (opens the file)"; fi
      ;;
    snapshot)
      [ -f "$f" ] || die "no database yet: $f"
      local name="${1:-$(date +%Y%m%d-%H%M%S)}"
      [[ "$name" =~ ^[A-Za-z0-9._-]+$ ]] || die "snapshot name: letters, digits, . _ - only"
      snap="$SNAP_DIR/$name.db"
      [ ! -e "$snap" ] || die "snapshot '$name' exists"
      port_busy "$(db_port)" && warn "db is running: the copy can miss writes still in the WAL; stop db for an exact copy"
      mkdir -p "$SNAP_DIR"
      cp "$f" "$snap"
      [ ! -f "$f-wal" ] || cp "$f-wal" "$snap-wal"
      step "snapshot: .dev/snapshots/$name.db"
      ;;
    snapshots|ls)
      if compgen -G "$SNAP_DIR/*.db" >/dev/null; then
        ls -1t "$SNAP_DIR"/*.db | sed 's#.*/##; s#\.db$##'
      else echo "(no snapshots)"; fi
      ;;
    restore)
      local name="${1:-}"; [ -n "$name" ] && [ "${name#-}" = "$name" ] || die "db restore <name> [--yes] (see: scripts/dev.sh db snapshots)"
      snap="$SNAP_DIR/$name.db"
      [ -f "$snap" ] || die "no snapshot '$name'"
      port_busy "$(db_port)" && die "db is running: scripts/dev.sh stop db (or stop gaffa) first"
      confirm "This replaces $f with snapshot '$name'." "$@" || { echo "Aborted."; return 0; }
      rm -f "$f" "$f-wal" "$f-shm"
      cp "$snap" "$f"
      [ ! -f "$snap-wal" ] || cp "$snap-wal" "$f-wal"
      step "restored '$name'"
      ;;
    reset)
      port_busy "$(db_port)" && die "db is running: scripts/dev.sh stop db (or stop gaffa) first"
      [ -f "$f" ] || { echo "nothing to reset: $f does not exist"; return 0; }
      confirm "This deletes the dev database $f." "$@" || { echo "Aborted."; return 0; }
      rm -f "$f" "$f-wal" "$f-shm"
      step "deleted; the next dev start re-applies every migration"
      ;;
    *) die "db: unknown subcommand '$sub' (info|shell|snapshot [name]|snapshots|restore <name>|reset [--yes])" ;;
  esac
}

cmd_setup() {
  ensure_dirs; load_env
  step "tools"
  local t ok=1
  for t in gaffa go node python; do
    if have "$t"; then note "$t" "$(command -v "$t")"; else ok=0; warn "$t not found"; fi
  done
  have gaffa    || warn "gaffa: cargo binstall gaffa (or cargo install gaffa)"
  step "pgsqlite"
  [ -f "$PGSQLITE_SRC/Cargo.toml" ] || [ -n "${PGSQLITE_BIN:-}" ] || { note pgsqlite "cloning the patched source into vendor/pgsqlite"; (cd "$ROOT" && $PGSQLITE_CLONE) || warn "clone failed; run it by hand: $PGSQLITE_CLONE"; }
  pgsqlite_build
  if pgsqlite_ok; then note pgsqlite "$(pgsqlite_bin)"; else ok=0; warn "pgsqlite not found: vendor/pgsqlite needs cargo (https://rustup.rs). Source: $PGSQLITE_CLONE"; fi
  step "go: download modules";  (cd "$ROOT/go-core" && go mod download)
  step "dashboard: npm ci";     (cd "$ROOT/dashboard" && npm ci)
  step "collector: venv + editable install"
  if [ ! -x "$VENV_PY" ]; then
    local py; py="$(command -v python3 || command -v python)" || die "python not found"
    (cd "$ROOT/collector" && "$py" -m venv venv)
  fi
  (cd "$ROOT/collector" && "$VENV_PY" -m pip install --quiet -e '.[dev]')
  if [ "$ok" = 1 ]; then step "done. Next: scripts/dev.sh dev"; else warn "install the missing tools above, then: scripts/dev.sh dev"; fi
}

cmd_build() {
  ensure_dirs
  local DEF=(core alertbot dashboard); resolve_names DEF "$@"
  local n
  for n in "${NAMES[@]}"; do
    case "$n" in
      db)        pgsqlite_build; pgsqlite_ok && note db "$(pgsqlite_bin)" ;;
      dashboard) step "dashboard: next build (production bundle)"; (cd "$ROOT/dashboard" && npm run build) ;;
      collector) step "collector: editable install"; (cd "$ROOT/collector" && "$(python_bin)" -m pip install --quiet -e '.[dev]') ;;
      *)         step "$n -> .dev/bin"; svc_compile "$n" || die "$n build failed" ;;
    esac
  done
}

cmd_test() {
  local targets=("$@"); [ ${#targets[@]} -gt 0 ] || targets=(all)
  has_flag all "${targets[@]}" && targets=(go collector dashboard)
  local t dsn
  for t in "${targets[@]}"; do
    case "$t" in
      go)
        # The integration tests apply raw PostgreSQL migrations and query
        # pg_tables: they need a real PostgreSQL, not the pgsqlite dev db.
        dsn="${TEST_POSTGRES_DSN:-}"
        if [ -n "$dsn" ] && [ "$DB_ENGINE" = pgsqlite ] && [[ "$dsn" == *":$(db_port)/"* ]]; then
          warn "TEST_POSTGRES_DSN points at the pgsqlite dev db: DB integration tests skip. Point it at a real PostgreSQL to run them."
          dsn=""
        fi
        step "go test ./...$([ -n "$dsn" ] && echo " (TEST_POSTGRES_DSN set)")"
        (cd "$ROOT/go-core" && TEST_POSTGRES_DSN="$dsn" go test ./...) ;;
      collector) step "pytest"; (cd "$ROOT/collector" && "$(python_bin)" -m pytest) ;;
      dashboard) step "vitest"; (cd "$ROOT/dashboard" && npm run test:unit) ;;
      e2e)       step "playwright"; (cd "$ROOT/dashboard" && npm run test:e2e) ;;
      *)         die "test: unknown target '$t' (go|collector|dashboard|e2e|all)" ;;
    esac
  done
}

cmd_lint() {
  step "go vet";  (cd "$ROOT/go-core" && go vet ./...)
  step "ruff";    (cd "$ROOT/collector" && "$(python_bin)" -m ruff check .)
  step "tsc";     (cd "$ROOT/dashboard" && npx tsc --noEmit)
  if engine_try; then
    step "compose config"
    compose config -q && compose --profile app config -q && compose_prod config -q
  else
    warn "no container engine: compose config check skipped"
  fi
}

# Images: dev compose profile "app" (prod images + local infra) or the prod compose.
cmd_images() {
  local target="$1"; shift
  local sub="${1:-up}"; shift || true
  local c=(compose --profile app)
  [ "$target" = prod ] && c=(compose_prod)
  case "$sub" in
    build)   "${c[@]}" build "$@" ;;
    rebuild) "${c[@]}" build --no-cache "$@" ;;
    up)      "${c[@]}" up -d --build "$@" ;;
    down)    "${c[@]}" down ;;
    restart) "${c[@]}" restart "$@" ;;
    ps)      "${c[@]}" ps -a ;;
    logs)    "${c[@]}" logs -f --tail 200 "$@" ;;
    config)  "${c[@]}" config ;;
    *) die "$target: unknown subcommand '$sub' (build|rebuild|up|down|restart|ps|logs|config)" ;;
  esac
}

cmd_status() {
  step "services"
  local n pid
  for n in "${ALL_SERVICES[@]}"; do
    if pid="$(svc_pid "$n")"; then printf '%-10s running (pid %s)\n' "$n" "$pid"
    else printf '%-10s stopped\n' "$n"; fi
  done
  step "db"
  cmd_db info
  step "core health"
  if have curl && curl -fsS -m 2 http://127.0.0.1:8080/healthz 2>/dev/null; then echo
  else echo "core not answering on :8080"; fi
}

newest_gaffa_log() { ls -1t "$LOG_DIR"/gaffa-*.log 2>/dev/null | head -n 1; }

cmd_logs() {
  local f; f="$(newest_gaffa_log)"
  [ -n "$f" ] || die "no gaffa log in .dev/logs yet (start: scripts/dev.sh dev)"
  note logs "${f#"$ROOT/"}"
  if [ $# -eq 0 ]; then tail -n 200 -F "$f"; return; fi
  svc_known "$1" || die "unknown service '$1' (known: ${ALL_SERVICES[*]})"
  tail -n 2000 -F "$f" | grep --line-buffered -F "] [$1] "
}

cmd_clean() {
  local n; for n in "${ALL_SERVICES[@]}"; do svc_stop_all "$n"; done
  rm -rf "$BIN_DIR" "$LOG_DIR" "$PID_DIR" "$DEV_DIR"/*.stamp
  step "removed .dev/bin, logs, pids (kept the database in .dev/data and .dev/snapshots)"
}

cmd_help() {
  engine_try 2>/dev/null || true
  cat <<EOF
pricehub dev CLI  (everything native: gaffa runs the Procfile, pgsqlite is the db)

Usage: scripts/dev.sh <command> [args]

  setup                         one-time: tool check (gaffa, pgsqlite), .env from
                                .env.example, go mod download, npm ci, collector venv
  dev [svc...] [-i]             gaffa runs the Procfile and WATCHES: Go rebuilds +
                                restarts on save, collector restarts, Next.js
                                hot-reloads. -i = gaffa TUI (start|s|r <name>, q).
                                Default: ${DEFAULT_DEV[*]}
  run [svc...] [-i]             same as dev, without watching
  stop [svc...]                 kill services (and their wrappers) left running
  status                        services, db file and port, core /healthz
  logs [svc]                    follow the newest gaffa log, optionally one service
  build [svc...]                native build: core, alertbot -> .dev/bin;
                                dashboard -> next build; collector -> pip install -e
  test [go|collector|dashboard|e2e|all]
  lint                          go vet, ruff, tsc (+ compose config -q if an engine exists)

  db info                       file, size, server state, DSN
  db shell                      psql to pgsqlite (falls back to sqlite3 on the file)
  db snapshot [name]            copy the db file to .dev/snapshots/<name>.db
  db snapshots                  list snapshots, newest first
  db restore <name> [--yes]     replace the db with a snapshot (db must be stopped)
  db reset [--yes]              delete the db (db must be stopped); next start migrates

  app   build|rebuild|up|down|restart|ps|logs|config [svc]
                                the production images on the DEV compose
                                (profile "app"); needs a container engine; uses
                                ports 8080/3000, so stop native services first
  prod  build|rebuild|up|down|restart|ps|logs|config [svc]
                                ops/compose/docker-compose.prod.yml
                                (project $PROD_PROJECT, secrets in ops/compose/.env.prod)
  clean                         stop services, remove .dev/ build, log and pid files
                                (keeps the database and snapshots)

Services: ${ALL_SERVICES[*]}
Engine:   ${ENGINE[*]:-none found} (only app/prod/lint; override: PRICEHUB_ENGINE)
Ports:    core 8080, dashboard 3000, db (pgsqlite) 55432 (PGSQLITE_PORT)
DB file:  .dev/data/pricehub.db (PGSQLITE_DB)

Examples:
  scripts/dev.sh dev                    # the usual loop
  scripts/dev.sh dev db core            # API only
  scripts/dev.sh dev -i                 # with the gaffa TUI
  scripts/dev.sh db snapshot seeded     # save the db, later: db restore seeded
  scripts/dev.sh prod build core-api    # rebuild one prod image
EOF
}

# ---------------------------------------------------------------- main
main() {
  local cmd="${1:-help}"; shift || true
  case "$cmd" in
    help|-h|--help) cmd_help ;;
    setup)  cmd_setup ;;
    _svc)   cmd_svc "$@" ;;
    dev)    load_env; cmd_dev 1 "$@" ;;
    run)    load_env; cmd_dev 0 "$@" ;;
    db)     load_env; cmd_db "$@" ;;
    psql)   load_env; cmd_db shell ;;
    infra)  die "infra is gone: dev runs pgsqlite natively (Procfile line 'db'). See: scripts/dev.sh db" ;;
    build)  load_env; cmd_build "$@" ;;
    stop)   if [ $# -eq 0 ]; then   # whole stack: the dev session (gaffa) too
              local sp; if sp="$(dev_session_pid)"; then kill_tree "$sp"; note dev "session stopped (pid $sp)"; fi
              rm -f "$(session_file)"
            fi
            resolve_names ALL_SERVICES "$@"; local n; for n in "${NAMES[@]}"; do svc_stop_all "$n"; done ;;
    status) load_env; cmd_status ;;
    logs)   cmd_logs "$@" ;;
    test)   load_env; cmd_test "$@" ;;
    lint)   cmd_lint ;;
    app)    load_env; cmd_images app "$@" ;;
    prod)   cmd_images prod "$@" ;;
    clean)  cmd_clean ;;
    *)      err "unknown command '$cmd'"; cmd_help; exit 2 ;;
  esac
}

main "$@"
