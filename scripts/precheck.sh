#!/usr/bin/env bash
# Local pre-PR check: gofmt/vet/test -short and vitest only for what changed.
#
# Usage: bash scripts/precheck.sh [--base REF]
#    or: make precheck
#
# Exit 0 = nothing to fix, 1 = a step failed, 2 = could not work out the base.
#
# Opt-in pre-push (not installed automatically):
#   echo 'bash scripts/precheck.sh' > .git/hooks/pre-push && chmod +x .git/hooks/pre-push
#
# PRECHECK_FULL=1 runs `make check` when that target exists.
#
# This script never invokes `go test` without `-short`.

set -euo pipefail

ROOT=$(git rev-parse --show-toplevel)
cd "$ROOT"

base_arg=""
while [[ $# -gt 0 ]]; do
	case "$1" in
	--base)
		if [[ $# -lt 2 ]]; then
			echo "precheck: --base needs a ref" >&2
			exit 2
		fi
		base_arg=$2
		shift 2
		;;
	*)
		echo "precheck: unknown argument: $1" >&2
		exit 2
		;;
	esac
done

if [[ "${PRECHECK_FULL:-}" == "1" ]]; then
	if make -n check >/dev/null 2>&1; then
		echo "==> PRECHECK_FULL=1: make check"
		exec make check
	fi
	echo "precheck: PRECHECK_FULL=1 but make check is missing; checking changed files"
fi

resolve_base() {
	if [[ -n $base_arg ]]; then
		if ! git rev-parse --verify --quiet "$base_arg" >/dev/null; then
			echo "precheck: cannot resolve --base $base_arg" >&2
			exit 2
		fi
		git merge-base HEAD "$base_arg" || {
			echo "precheck: cannot merge-base HEAD and $base_arg" >&2
			exit 2
		}
		return
	fi
	local ref mb
	for ref in origin/main main; do
		if git rev-parse --verify --quiet "$ref" >/dev/null; then
			if mb=$(git merge-base HEAD "$ref" 2>/dev/null); then
				echo "$mb"
				return
			fi
		fi
	done
	echo "precheck: cannot work out merge-base with origin/main or main" >&2
	exit 2
}

base=$(resolve_base)
echo "precheck: base $base"

mapfile -t files < <({
	git diff --name-only "$base"...HEAD
	git diff --name-only --cached
	git diff --name-only
	git ls-files --others --exclude-standard
} | sed 's#^\./##' | grep -v '^$' | sort -u)

if [[ ${#files[@]} -eq 0 ]]; then
	echo "precheck: no changed files"
	echo "precheck: ok"
	exit 0
fi

echo "precheck: ${#files[@]} changed file(s)"
printf '  %s\n' "${files[@]}"

hot=$ROOT/scripts/hotfiles.txt
if [[ -f $hot ]]; then
	while IFS=$'\t' read -r path reason || [[ -n ${path:-} ]]; do
		[[ $path =~ ^[[:space:]]*# ]] && continue
		[[ -z ${path// /} ]] && continue
		for f in "${files[@]}"; do
			if [[ $f == "$path" ]]; then
				if [[ -n ${reason:-} ]]; then
					echo "precheck: warning: hot file $f ($reason)"
				else
					echo "precheck: warning: hot file $f"
				fi
			fi
		done
	done <"$hot"
fi

backend_go=0
frontend=0
frontend_check=0
go_files=()
frontend_related=()

for f in "${files[@]}"; do
	if [[ $f == backend/* && $f == *.go ]]; then
		backend_go=1
		if [[ -f $f ]]; then
			go_files+=("$f")
		fi
	fi
	if [[ $f == frontend/* ]]; then
		frontend=1
		rel=${f#frontend/}
		case $rel in
		*.ts | *.tsx | *.svelte | *.js | *.jsx)
			frontend_related+=("$rel")
			;;
		esac
		case $rel in
		*.ts | *.tsx | *.svelte)
			frontend_check=1
			;;
		esac
	fi
done

if [[ $backend_go -eq 0 && $frontend -eq 0 ]]; then
	echo "precheck: docs/script-only; skipping Go and vitest"
	echo "precheck: ok"
	exit 0
fi

fail=0
step_t0=0

start_step() {
	echo "==> $*"
	step_t0=$SECONDS
}

end_step() {
	local verdict=${1:-ok}
	echo "    $verdict $((SECONDS - step_t0))s"
}

go_test_short() {
	local a has_short=0
	for a in "$@"; do
		if [[ $a == -short ]]; then
			has_short=1
		fi
		if [[ $a == ./... ]]; then
			echo "precheck: refusing go test ./...; packages must be listed" >&2
			return 1
		fi
	done
	if [[ $has_short -ne 1 ]]; then
		echo "precheck: refusing go test without -short" >&2
		return 1
	fi
	(cd "$ROOT/backend" && go test "$@")
}

# Map changed .go files to packages, then add every package that imports them
# (Imports + TestImports + XTestImports), transitively. Uses go list -f only.
reverse_importers() {
	local listfmt pkg dir rel abs importer imps grew tmp_dirs tmp_imps
	declare -A dir_to_pkg=()
	declare -A pkg_imports=()
	declare -A need=()

	tmp_dirs=$(mktemp)
	tmp_imps=$(mktemp)
	listfmt='{{.ImportPath}} {{.Dir}}'
	if ! (cd "$ROOT/backend" && go list -f "$listfmt" ./... >"$tmp_dirs"); then
		rm -f "$tmp_dirs" "$tmp_imps"
		return 1
	fi
	listfmt='{{.ImportPath}} {{range .Imports}}{{.}} {{end}}{{range .TestImports}}{{.}} {{end}}{{range .XTestImports}}{{.}} {{end}}'
	if ! (cd "$ROOT/backend" && go list -f "$listfmt" ./... >"$tmp_imps"); then
		rm -f "$tmp_dirs" "$tmp_imps"
		return 1
	fi

	while read -r pkg dir; do
		[[ -n $pkg && -n $dir ]] || continue
		dir_to_pkg["$dir"]=$pkg
	done <"$tmp_dirs"

	while read -r pkg imps; do
		[[ -n $pkg ]] || continue
		pkg_imports["$pkg"]=$imps
	done <"$tmp_imps"
	rm -f "$tmp_dirs" "$tmp_imps"

	for rel in "${files[@]}"; do
		[[ $rel == *.go && $rel == backend/* ]] || continue
		dir="$ROOT/${rel%/*}"
		if [[ -v "dir_to_pkg[$dir]" ]]; then
			need["${dir_to_pkg[$dir]}"]=1
		fi
	done

	grew=1
	while [[ $grew -eq 1 ]]; do
		grew=0
		for importer in "${!pkg_imports[@]}"; do
			[[ -z ${need[$importer]+x} ]] || continue
			imps=${pkg_imports[$importer]}
			for pkg in $imps; do
				if [[ -n ${need[$pkg]+x} ]]; then
					need["$importer"]=1
					grew=1
					break
				fi
			done
		done
	done

	if [[ ${#need[@]} -eq 0 ]]; then
		return 0
	fi
	for pkg in "${!need[@]}"; do
		printf '%s\n' "$pkg"
	done | sort
}

if [[ $backend_go -eq 1 ]]; then
	if [[ ${#go_files[@]} -gt 0 ]]; then
		start_step "gofmt -l (${#go_files[@]} file(s))"
		unformatted=$(gofmt -l "${go_files[@]}" || true)
		if [[ -n $unformatted ]]; then
			end_step FAIL
			echo "precheck: gofmt needed:"
			printf '%s\n' "$unformatted"
			fail=1
		else
			end_step ok
		fi
	fi

	packages=()
	start_step "go list reverse-importers"
	pkgfile=$(mktemp)
	if ! reverse_importers >"$pkgfile"; then
		end_step FAIL
		rm -f "$pkgfile"
		echo "precheck: go list reverse-importers failed"
		fail=1
	else
		mapfile -t packages <"$pkgfile"
		rm -f "$pkgfile"
		end_step ok
	fi
	if [[ $fail -eq 0 && ${#packages[@]} -eq 0 ]]; then
		echo "precheck: no Go packages for changed files"
	elif [[ ${#packages[@]} -gt 0 ]]; then
		printf '  %s\n' "${packages[@]}"
		start_step "go vet ${#packages[@]} package(s)"
		if (cd "$ROOT/backend" && go vet "${packages[@]}"); then
			end_step ok
		else
			end_step FAIL
			fail=1
		fi
		start_step "go test -short ${#packages[@]} package(s)"
		if go_test_short -short "${packages[@]}"; then
			end_step ok
		else
			end_step FAIL
			fail=1
		fi
	fi
fi

if [[ $frontend -eq 1 ]]; then
	if [[ ${#frontend_related[@]} -gt 0 ]]; then
		start_step "npx vitest related --run (${#frontend_related[@]} file(s))"
		if (cd "$ROOT/frontend" && npx vitest related --run "${frontend_related[@]}"); then
			end_step ok
		else
			end_step FAIL
			fail=1
		fi
	else
		echo "==> frontend changed, no ts/svelte/js to feed vitest related"
	fi
	if [[ $frontend_check -eq 1 ]]; then
		start_step "npm run check"
		if (cd "$ROOT/frontend" && npm run check); then
			end_step ok
		else
			end_step FAIL
			fail=1
		fi
	fi
fi

if [[ $fail -ne 0 ]]; then
	echo "precheck: failed"
	exit 1
fi
echo "precheck: ok"
exit 0
