#!/usr/bin/env bash
# Validate a GitHub PR body against the stable headings in
# .github/pull_request_template.md. Usage:
#   scripts/check-pr-body.sh <pr-body.md>
# Self-test (good + bad samples): bash scripts/check-pr-body.test.sh
set -euo pipefail

HEADINGS='Ticket
What changed
Files touched
Schema change
Tests
UI
Blocked by / conflicts'

usage() {
	echo "usage: $0 <pr-body.md>" >&2
	exit 2
}

fail() {
	echo "check-pr-body: $1" >&2
	exit 1
}

[[ $# -eq 1 ]] || usage
file=$1
[[ -f $file ]] || { echo "check-pr-body: not a file: $file" >&2; exit 2; }

found=$(grep -E '^## ' "$file" | sed 's/\r$//; s/^## //' || true)
[[ -n $found ]] || fail "no ## headings in $file"

expected_n=$(printf '%s\n' "$HEADINGS" | grep -c .)
found_n=$(printf '%s\n' "$found" | grep -c .)
[[ $found_n -eq $expected_n ]] || fail "expected $expected_n ## headings, found $found_n"

while IFS= read -r expected; do
	n=$(printf '%s\n' "$found" | grep -Fxc -- "$expected" || true)
	[[ $n -eq 1 ]] || fail "heading ## $expected must appear exactly once (found $n)"
done <<EOF
$HEADINGS
EOF

i=1
while IFS= read -r h; do
	expected=$(printf '%s\n' "$HEADINGS" | sed -n "${i}p")
	[[ $h == "$expected" ]] || fail "headings out of order: expected ## $expected, found ## $h"
	i=$((i + 1))
done <<EOF
$found
EOF

echo "check-pr-body: ok ($file)"
