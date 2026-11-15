# Gate 0 instrument: pricehub

The Gate 0 demand artifact instrument: a static landing page (`index.html`) that captures per-feed demand, plus the tracker and counting rules in this folder.

## Files

| File | What it is |
|------|------------|
| `index.html` | Static landing page with the per-feed submission builder and presale payment block. Single file, Google Fonts CDN as the only external dependency, deployable on any static host. |
| `GATE0-TRACKER.csv` | The demand tracker. One row per submission captured by the page's submission template. |
| `README.md` | This file: counting rules, memo reconciliation, deploy checklist. |

## The Gate 0 bar

Spec G6: ≥ 5 presales in real VND or ≥ 10 named commitments. The instrument attributes demand per feed ("Bạn cần feed nào trước?") and records provenance-sensitivity per commitment, so Gate 0 evidence can later settle Alternative A (buy vs operate).

## What counts toward Gate 0

- **Presale (real VND):** `transfer_confirmed = y` AND `amount_vnd` exactly 750000 AND the transfer memo parses as `PH<FEED><YYMMDD>` matching the entry's feed code and date segment. Real money moved.
- **Named commitment:** contact reachable (replied via the receive channel) AND feed pick AND provenance-sensitivity answer recorded. No money moved.
- Either path also records provenance-sensitivity (bắt buộc / nên có / không quan trọng).
- Unmatched transfers and wrong-amount transfers are NOT counted; they stay in the tracker as notes (evidence, never deleted).
- Not-counted rows keep status `closed-lost` or a notes entry; the tracker is append-and-annotate, not delete.

## Memo reconciliation procedure

1. Filter the bank or SePay statement for transfers of exactly 750,000 VND.
2. Parse each memo: `PH` + feed code + `YYMMDD`. Feed codes: `GTC`, `EXN`, `VNT`, `RBF`.
3. Match the sender name against `contact_handle` in the tracker.
4. Confirmed match: set `transfer_confirmed=y`, `confirmation_date` = the bank's value date, `status=paid`. The row now counts toward the presales bar.
5. Collision rule: two same-feed, same-day presales share a memo. Resolve by asking via the receive channel, correct one entry, and note the fix in `notes`.
6. No match: record as an unmatched transfer in `notes` of the nearest row (or a new row with status `closed-lost`), never counted until matched.

## Before you deploy

1. Save the operator's static bank QR to `gate0/assets/qr-presale.png` and swap the placeholder slot (the HTML comment `OPERATOR:` in `index.html` marks the exact spot).
2. Fill the payment block placeholders: bank name, account number, recipient name (marked `[điền trước khi triển khai]`).
3. Fill the receive channel: the Zalo handle or email that receives submissions (the mailto draft goes to `hello@pricehub.vn`, swap if needed).
4. Confirm the refund-window copy in the payment block (default: refund on request if launch slips past 3 months from the transfer date).
5. Optionally point the mailto draft at the operator's live inbox before go-live.

## Deploy

Static hosting, any host, no build step. Upload the `gate0/` folder; the page is self-contained apart from the Google Fonts CDN link. The instrument works identically from `file://` for testing.

Host-side security headers the page cannot set itself (set them at the host, e.g. Caddy): enforce HTTPS with HSTS, and send `X-Frame-Options: DENY` (or a CSP `frame-ancestors 'none'` header; the meta CSP on the page cannot carry frame-ancestors). The page ships with a meta CSP locking scripts to inline-only and network access off; the host headers add transport and framing protection on top.
