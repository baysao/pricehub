"""Phase 0 verification gate checker.

Reads every gate-*.md in this directory, parses its frontmatter, validates the
status against the Findings and Decision content, prints a readiness table and
exits 0 only when every gate reads verified. Read-only, stdlib only.

Usage:
    python ops/phase0/check.py [--report-only]
"""

import argparse
import re
import sys
from pathlib import Path

PLACEHOLDER = "[operator fills:"
GLOB = "gate-*.md"
FM_KEYS = ("gate", "title", "status", "owner", "updated", "oq")


def parse_frontmatter(text):
    """Return (dict of key: value, None) or (None, error string)."""
    lines = text.split("\n")
    if not lines or lines[0].strip() != "---":
        return None, "frontmatter missing (file must start with ---)"
    try:
        end = lines.index("---", 1)
    except ValueError:
        return None, "frontmatter not closed (no second --- line)"
    fm = {}
    for line in lines[1:end]:
        m = re.match(r"^([a-z]+):\s*(.*?)\s*$", line)
        if not m:
            continue
        key, value = m.group(1), m.group(2)
        if key in FM_KEYS and key not in fm:
            fm[key] = value
    return fm, None


def section_text(text, heading):
    """Return the text under a '## <heading>' section, up to the next '## '."""
    m = re.search(r"^## " + re.escape(heading) + r"\s*$", text, re.M)
    if not m:
        return None
    rest = text[m.end():]
    stop = re.search(r"^## ", rest, re.M)
    body = rest[: stop.start()] if stop else rest
    return body.strip()


def check_gate(path):
    """Return one record: {file, gate_id, title, status, verified, problems[]}."""
    rec = {"file": path.name, "gate_id": "?", "title": "(untitled)",
           "status": "INVALID", "verified": False, "problems": []}
    try:
        text = path.read_text(encoding="utf-8")
    except OSError as exc:
        rec["problems"].append("unreadable: {}".format(exc))
        return rec
    fm, err = parse_frontmatter(text)
    if fm is None:
        rec["problems"].append(err)
        return rec
    rec["gate_id"] = fm.get("gate", "?")
    rec["title"] = fm.get("title", "(untitled)")
    status = fm.get("status")
    if not status:
        rec["problems"].append("frontmatter has no status field")
        return rec
    if status not in ("draft", "verified"):
        rec["problems"].append(
            "status is '{}', want 'draft' or 'verified'".format(status))
        return rec
    rec["status"] = status
    if status == "draft":
        return rec
    for heading in ("Findings", "Decision"):
        body = section_text(text, heading)
        if body is None:
            rec["problems"].append(
                "missing '## {}' section".format(heading))
        elif body == "" or body.startswith(PLACEHOLDER):
            rec["problems"].append(
                "'## {}' still holds the placeholder".format(heading))
    rec["verified"] = not rec["problems"]
    return rec


def main():
    ap = argparse.ArgumentParser(description=__doc__.splitlines()[0])
    ap.add_argument("--report-only", action="store_true",
                    help="print the table without the remediation hint")
    args = ap.parse_args()

    here = Path(__file__).resolve().parent
    files = sorted(here.glob(GLOB))
    if not files:
        print("no {} files found in {}".format(GLOB, here))
        return 1

    records = [check_gate(p) for p in files]
    width = max(len(r["gate_id"]) for r in records) + 1
    for r in records:
        label = r["status"]
        if r["problems"]:
            label = "INVALID: " + "; ".join(r["problems"])
        print("{:<{w}} {:<8} {} ({})".format(
            r["gate_id"], "[{}]".format(label), r["title"], r["file"], w=width))
    verified = sum(1 for r in records if r["verified"])
    print("{}/{} verified".format(verified, len(records)))
    if verified < len(records) and not args.report_only:
        print("Phase 0 exit requires every gate verified: fill the Findings and "
              "Decision sections, then set status: verified.")
    return 0 if verified == len(records) else 1


if __name__ == "__main__":
    sys.exit(main())
