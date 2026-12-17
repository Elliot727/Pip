#!/usr/bin/env bash
# Good body and template must pass; bad body (missing Tests) must fail.
set -euo pipefail

ROOT=$(cd "$(dirname "$0")/.." && pwd)
cd "$ROOT"

fail() {
	echo "check-pr-body.test: $1" >&2
	exit 1
}

scripts/check-pr-body.sh scripts/testdata/pr-body-good.md >/dev/null
scripts/check-pr-body.sh .github/pull_request_template.md >/dev/null

set +e
scripts/check-pr-body.sh scripts/testdata/pr-body-bad.md >/dev/null 2>&1
st=$?
set -e
[[ $st -eq 1 ]] || fail "bad body: expected exit 1, got $st"

n=$(wc -l < .github/pull_request_template.md)
[[ $n -le 40 ]] || fail "template is $n lines (want ≤40)"

if grep -E '^[[:space:]]*- \[[ xX]\]' .github/pull_request_template.md >/dev/null; then
	fail "template has a checkbox wall"
fi

echo "check-pr-body.test: ok"
