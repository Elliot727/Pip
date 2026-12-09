#!/usr/bin/env bash
# Read-only report: which hot files other open branches touch.
# Exit 0 always except usage. No gh. Network only with --fetch.
set -u

usage() {
	cat <<'EOF' >&2
Usage: overlap.sh [--fetch] --churn [DAYS] | --mine | --branches

  --churn [DAYS]  top 15 files changed on origin/main (default 30 days)
  --mine          files on this branch vs merge-base; hot + predicted conflicts
  --branches      files on other origin/* branches vs main, and overlap with HEAD
  --fetch         git fetch --prune before the report (optional)

Exit 0 except usage. No gh. Read-only besides --fetch.
EOF
	exit 2
}

on_error() {
	echo "overlap.sh: command failed (exit $1); still exiting 0" >&2
	exit 0
}
trap 'on_error $?' ERR

ROOT=$(git rev-parse --show-toplevel 2>/dev/null) || {
	echo "overlap.sh: not a git repository" >&2
	trap - ERR
	exit 0
}
HOTFILE="$ROOT/scripts/hotfiles.txt"
GIT=(git -C "$ROOT")

FETCH=0
MODE=
DAYS=30
while [ $# -gt 0 ]; do
	case $1 in
	--fetch)
		FETCH=1
		shift
		;;
	--churn)
		[ -z "$MODE" ] || usage
		MODE=churn
		shift
		if [ $# -gt 0 ] && [[ $1 =~ ^[0-9]+$ ]]; then
			DAYS=$1
			shift
		fi
		;;
	--mine)
		[ -z "$MODE" ] || usage
		MODE=mine
		shift
		;;
	--branches)
		[ -z "$MODE" ] || usage
		MODE=branches
		shift
		;;
	-h | --help) usage ;;
	*) usage ;;
	esac
done
[ -n "$MODE" ] || usage

if [ "$FETCH" -eq 1 ]; then
	"${GIT[@]}" fetch --prune
fi

if [ "$("${GIT[@]}" rev-parse --is-shallow-repository 2>/dev/null)" = true ]; then
	echo "shallow clone: git fetch --unshallow  (history and merge-base may be incomplete)"
	echo
fi

main_ref() {
	if "${GIT[@]}" rev-parse --verify -q origin/main >/dev/null; then
		echo origin/main
	elif "${GIT[@]}" rev-parse --verify -q main >/dev/null; then
		echo main
	else
		echo ""
	fi
}

MAIN=$(main_ref)
if [ -z "$MAIN" ]; then
	echo "overlap.sh: no origin/main (or main) ref" >&2
	trap - ERR
	exit 0
fi

load_hot() {
	HOT=()
	[ -f "$HOTFILE" ] || return 0
	while IFS= read -r line || [ -n "$line" ]; do
		case $line in
		'' | \#*) continue ;;
		esac
		local path=${line%%[[:space:]]*}
		[ -n "$path" ] && HOT+=("$path")
	done <"$HOTFILE"
}

is_hot() {
	local f=$1 h
	for h in "${HOT[@]+"${HOT[@]}"}"; do
		[ "$f" = "$h" ] && return 0
	done
	return 1
}

line_flag() {
	local f=$1 path="$ROOT/$1" n
	if [ ! -f "$path" ]; then
		echo "  (missing)"
		return
	fi
	n=$(wc -l <"$path")
	n=${n// /}
	if [ "$n" -gt 1000 ]; then
		echo "  (>1000 lines)"
	fi
}

changed_vs_main() {
	local tip=$1
	"${GIT[@]}" diff --name-only --ignore-submodules "${MAIN}...${tip}" 2>/dev/null | sort -u
}

git_major_minor() {
	local v
	v=$("${GIT[@]}" version | awk '{print $3}')
	v=${v%%.windows*}
	local major=${v%%.*}
	local rest=${v#*.}
	local minor=${rest%%.*}
	echo "$major $minor"
}

has_merge_tree_write() {
	local major minor
	read -r major minor <<<"$(git_major_minor)"
	[ "$major" -gt 2 ] || { [ "$major" -eq 2 ] && [ "$minor" -ge 38 ]; }
}

mode_churn() {
	echo "Churn on ${MAIN} in the last ${DAYS} days (top 15):"
	local counts
	counts=$("${GIT[@]}" log --since="${DAYS} days ago" --name-only --pretty=format: "$MAIN" | grep -v '^$' | sort | uniq -c | sort -nr | head -15)
	if [ -z "$counts" ]; then
		echo "  (none)"
		return
	fi
	while read -r count path; do
		[ -n "$path" ] || continue
		printf '  %4s  %s%s\n' "$count" "$path" "$(line_flag "$path")"
	done <<<"$counts"
}

mode_mine() {
	load_hot
	local head base
	head=$("${GIT[@]}" rev-parse --abbrev-ref HEAD)
	base=$("${GIT[@]}" merge-base HEAD "$MAIN" 2>/dev/null) || {
		echo "overlap.sh: no merge-base with ${MAIN}"
		return
	}
	echo "Current branch ${head} vs ${MAIN} (merge-base ${base:0:7}):"
	local files
	files=$(changed_vs_main HEAD)
	if [ -z "$files" ]; then
		echo "  (no files changed)"
	else
		while IFS= read -r f; do
			if is_hot "$f"; then
				printf '  %s  [hot]\n' "$f"
			else
				printf '  %s\n' "$f"
			fi
		done <<<"$files"
	fi
	echo
	echo "Predicted conflicts with ${MAIN}:"
	if ! has_merge_tree_write; then
		echo "  need git 2.38+ for merge-tree --write-tree (have $("${GIT[@]}" version | awk '{print $3}'))"
		return
	fi
	local out status=0
	out=$("${GIT[@]}" merge-tree --write-tree --no-messages --name-only HEAD "$MAIN") || status=$?
	if [ "$status" -eq 0 ]; then
		echo "  (none)"
		return
	fi
	local line printed=0
	while IFS= read -r line; do
		[[ "$line" =~ ^[0-9a-f]{40}$ ]] && continue
		[ -z "$line" ] && continue
		printf '  %s\n' "$line"
		printed=1
	done <<<"$out"
	if [ "$printed" -eq 0 ]; then
		echo "  (merge-tree exit $status; no paths listed)"
	fi
}

mode_branches() {
	echo "Other origin/* branches vs ${MAIN}, overlap with HEAD:"
	local mine names b files overlap
	mine=$(changed_vs_main HEAD)
	names=$("${GIT[@]}" for-each-ref --format='%(refname:short)' refs/remotes/origin)
	if [ -z "$names" ]; then
		echo "  (no origin remotes)"
		return
	fi
	local current
	current=$("${GIT[@]}" rev-parse --abbrev-ref --symbolic-full-name @{upstream} 2>/dev/null || true)
	while IFS= read -r b; do
		[ -n "$b" ] || continue
		case $b in
		origin | origin/HEAD | origin/main | origin/master) continue ;;
		esac
		[ "$b" = "$current" ] && continue
		[ "$("${GIT[@]}" rev-parse "$b")" = "$("${GIT[@]}" rev-parse HEAD)" ] && continue
		files=$(changed_vs_main "$b")
		echo
		echo "$b"
		if [ -z "$files" ]; then
			echo "  files: (none vs ${MAIN})"
			echo "  overlap: (none)"
			continue
		fi
		echo "  files:"
		while IFS= read -r f; do
			printf '    %s\n' "$f"
		done <<<"$files"
		if [ -n "$mine" ]; then
			overlap=$(comm -12 <(printf '%s\n' "$mine") <(printf '%s\n' "$files"))
		else
			overlap=
		fi
		if [ -z "$overlap" ]; then
			echo "  overlap: (none)"
		else
			echo "  overlap:"
			while IFS= read -r f; do
				printf '    %s\n' "$f"
			done <<<"$overlap"
		fi
	done <<<"$names"
}

case $MODE in
churn) mode_churn ;;
mine) mode_mine ;;
branches) mode_branches ;;
esac

trap - ERR
exit 0
