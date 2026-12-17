#!/bin/sh
# Start the Go API, then Caddy. Docker SIGTERM stops both.
set -eu

db="${PIP_DB:-/data/pip.db}"
mkdir -p "$(dirname "$db")" \
	"${XDG_CONFIG_HOME:-/tmp/caddy-config}" \
	"${XDG_DATA_HOME:-/tmp/caddy-data}"

/usr/local/bin/pip &
pip_pid=$!
caddy run --config /etc/caddy/Caddyfile --adapter caddyfile &
caddy_pid=$!

stopping=0
shutdown() {
	if [ "$stopping" -ne 0 ]; then
		return
	fi
	stopping=1
	kill -TERM "$caddy_pid" "$pip_pid" 2>/dev/null || true
}
trap shutdown TERM INT HUP

pip_status=0
caddy_status=0
while :; do
	if ! kill -0 "$pip_pid" 2>/dev/null; then
		wait "$pip_pid" || pip_status=$?
		shutdown
		wait "$caddy_pid" 2>/dev/null || caddy_status=$?
		exit "$pip_status"
	fi
	if ! kill -0 "$caddy_pid" 2>/dev/null; then
		wait "$caddy_pid" || caddy_status=$?
		shutdown
		wait "$pip_pid" 2>/dev/null || pip_status=$?
		exit "$caddy_status"
	fi
	sleep 1
done
