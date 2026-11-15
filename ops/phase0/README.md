# Phase 0 verification gates

These are the ROADMAP Phase 0 verification artifacts. Each gate file records one operator ruling or verification result. Before Phase 0 closes, every gate reads `status: verified` with real Findings and Decision content, and `python ops/phase0/check.py` exits 0.

This directory records operator verification only. Demand collection and presale tracking live in `gate0/`.

## The gates

| File | Gate | Open question | Verified when |
|------|------|---------------|---------------|
| gate-01-providers.md | Provider list, entities and MT5 servers | OQ1 | Every feed candidate has its legal entity, MT5 server name, account pool size and pinned feed_id; the four landing feed IDs (GTC, EXN, VNT, RBF) are pinned |
| gate-02-mt5api.md | mt5api evaluation on Windows | - | The Windows smoke test (connect, XAUUSD/BTCUSD snapshot, tick fields, disconnect) is recorded; library terms and Python version are pinned |
| gate-03-standby.md | Standby and session policy | OQ2 | Warm versus cold is ruled, the concurrent-session policy is set, and the monthly cost delta is stated |
| gate-04-symbols.md | Symbol mapping per feed | - | XAUUSD and BTCUSD are mapped per feed with digits and contract metadata; the draft feed-config values are ready for Phase 1 |
| gate-05-rights.md | Distribution rights per feed | OQ4 | The redistribution scope (display, regions, redistribution) is recorded per feed with its evidence |
| gate-06-disk-audit.md | MT5 terminal disk audit | OQ5 | Terminal data directories are audited, backup exclusions are listed, and the final storage-claim wording is written |
| gate-07-sepay-sandbox.md | SePay sandbox E2E and receiving bank | - | A sandbox webhook is verified end to end and the receiving bank credited a test QR transfer |
| gate-08-wallets.md | MoMo and ZaloPay status | OQ3 | Merchant-approval status per channel is recorded; unapproved channels stay hidden |
| gate-09-international.md | VN-only scope decision | OQ6, OQ16 | VN-only is confirmed and the enforcement point is recommended |

## Filling a gate

1. Open the gate file.
2. Answer every numbered question under "What this artifact must answer" in the Findings section.
3. Write the ruling in the Decision section, one paragraph.
4. Set `status: verified` in the frontmatter and update `updated`.

The runner rejects a `verified` status whose Findings or Decision still hold the `[operator fills:` placeholder.

## Checking readiness

```bash
python ops/phase0/check.py
```

The runner prints one row per gate, then `N/9 verified`. It exits 0 only when all nine gates verify. `--report-only` drops the remediation hint; the exit code stays the same.

The gate count comes from the `gate-*.md` files in this directory, never from a constant in the runner. Adding a gate file adds a row.

## Phase 0 exit rule

`python ops/phase0/check.py` must exit 0 (9/9 verified) before the Phase 0 exit gate closes. The command is read-only and runs the same on Windows Git Bash and POSIX. A debt row or the phase gate can run this exact command string as its check; the runner never edits the gate files.
