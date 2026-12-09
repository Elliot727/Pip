#!/usr/bin/env bash
# Compare `go test -short -coverprofile` against backend/coverage-floors.txt.
#
# Usage: bash scripts/check-coverage.sh
#
# Exit 0 if every listed package is at or above its floor, 1 if a floor is
# broken or a test failed, 2 if the floors file or a package path is missing.
# Always uses -short. Never runs the long suite.

set -euo pipefail

ROOT=$(git rev-parse --show-toplevel 2>/dev/null) || {
	echo "check-coverage: not a git repository" >&2
	exit 2
}

FLOORS="$ROOT/backend/coverage-floors.txt"
[[ -f $FLOORS ]] || {
	echo "check-coverage: missing $FLOORS" >&2
	exit 2
}

WORKDIR=$(mktemp -d)
trap 'rm -rf "$WORKDIR"' EXIT

fail=0
rows=0

printf '%-18s %10s %10s %s\n' package coverage floor status
echo "------------------------------------------------"

while read -r pkg floor rest; do
	[[ -z ${pkg:-} || $pkg == \#* ]] && continue
	if [[ -z ${floor:-} || -n ${rest:-} ]]; then
		echo "check-coverage: bad line in $FLOORS: $pkg ${floor:-} ${rest:-}" >&2
		exit 2
	fi
	dir="$ROOT/backend/$pkg"
	[[ -d $dir ]] || {
		echo "check-coverage: no package dir $dir" >&2
		exit 2
	}

	profile="$WORKDIR/${pkg//\//_}.out"
	echo "==> $pkg" >&2
	(
		cd "$ROOT/backend"
		go test -short -coverprofile="$profile" "./$pkg/"
	) >&2

	cov=$(go tool cover -func="$profile" | awk '/^total:/ { gsub(/%/, "", $NF); print $NF; exit }')
	[[ -n $cov ]] || {
		echo "check-coverage: no total in cover profile for $pkg" >&2
		exit 1
	}

	status=ok
	if awk -v c="$cov" -v f="$floor" 'BEGIN { exit !(c + 0 < f + 0) }'; then
		status=FAIL
		fail=1
	fi
	printf '%-18s %9s%% %9s%% %s\n' "$pkg" "$cov" "$floor" "$status"
	rows=$((rows + 1))
done <"$FLOORS"

[[ $rows -gt 0 ]] || {
	echo "check-coverage: no packages in $FLOORS" >&2
	exit 2
}

if [[ $fail -ne 0 ]]; then
	echo "check-coverage: coverage floor failed" >&2
	exit 1
fi
echo "check-coverage: ok ($rows packages)"
