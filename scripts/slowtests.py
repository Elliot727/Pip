#!/usr/bin/env python3
"""Print go test -json events slower than 500ms, plus package totals.

Does not need make. Typical use:

  cd backend && go test -short -json ./... | python3 ../scripts/slowtests.py
  python3 scripts/slowtests.py
  python3 scripts/slowtests.py --min 0.2

With no stdin pipe, the script runs `go test -short -json ./...` in backend/.
"""

from __future__ import annotations

import argparse
import json
import os
import subprocess
import sys
from collections import defaultdict


def git_root() -> str:
    out = subprocess.check_output(
        ["git", "rev-parse", "--show-toplevel"], text=True
    )
    return out.strip()


def parse_events(lines):
    tests = []
    packages = []
    for raw in lines:
        raw = raw.strip()
        if not raw:
            continue
        try:
            ev = json.loads(raw)
        except json.JSONDecodeError:
            continue
        action = ev.get("Action")
        if action not in ("pass", "fail", "skip"):
            continue
        elapsed = float(ev.get("Elapsed") or 0)
        pkg = ev.get("Package") or ""
        name = ev.get("Test")
        if name:
            tests.append((elapsed, action, pkg, name))
        elif pkg:
            packages.append((elapsed, action, pkg))
    tests.sort(reverse=True)
    packages.sort(reverse=True)
    return tests, packages


def short_pkg(pkg: str) -> str:
    if "/internal/" in pkg:
        return pkg.split("/internal/", 1)[1]
    return pkg.rsplit("/", 1)[-1]


def report(tests, packages, min_s: float) -> None:
    slow = [row for row in tests if row[0] >= min_s]
    print(f"tests ≥ {min_s:g}s ({len(slow)})")
    if not slow:
        print("  (none)")
    for elapsed, action, pkg, name in slow:
        mark = "" if action == "pass" else f" [{action}]"
        print(f"  {elapsed:7.3f}s  {short_pkg(pkg):24}  {name}{mark}")
    print()
    print("package totals")
    for elapsed, action, pkg in packages:
        mark = "" if action == "pass" else f" [{action}]"
        print(f"  {elapsed:7.3f}s  {pkg}{mark}")
    print()
    bg = sum(e for e, _, p in packages if p.endswith("/internal/bg"))
    wall = sum(e for e, _, _ in packages)
    print(f"internal/bg {bg:.3f}s   all packages {wall:.3f}s")


def run_go_test(backend: str) -> list[str]:
    proc = subprocess.run(
        ["go", "test", "-short", "-json", "./..."],
        cwd=backend,
        check=False,
        stdout=subprocess.PIPE,
        stderr=subprocess.STDOUT,
        text=True,
    )
    lines = proc.stdout.splitlines()
    if proc.returncode != 0:
        # Still try to report timings; dump a hint if JSON parse finds no tests.
        sys.stderr.write(
            f"slowtests.py: go test exited {proc.returncode}\n"
        )
    return lines


def main() -> int:
    ap = argparse.ArgumentParser(description=__doc__)
    ap.add_argument(
        "--min",
        type=float,
        default=0.5,
        help="seconds; print tests at or above this (default 0.5)",
    )
    args = ap.parse_args()

    if sys.stdin.isatty():
        root = git_root()
        lines = run_go_test(os.path.join(root, "backend"))
    else:
        lines = sys.stdin.read().splitlines()

    tests, packages = parse_events(lines)
    if not tests and not packages:
        print("slowtests.py: no go test -json events", file=sys.stderr)
        return 1
    report(tests, packages, args.min)
    return 0


if __name__ == "__main__":
    sys.exit(main())
