#!/bin/sh
# Control the sidekick relay ON the MPC: sh relay.sh start|stop|restart|status|password reset
# Installed next to the binary as relay.sh in the addin folder (/data/mpc-addins/sidekick).
# The panel add-in starts it when the MPC app starts. Address and port come from
# sidekick.conf in the same folder (bind=, port=).
#
# The MPC's shell has no pkill/pgrep (and pidof isn't guaranteed), so processes
# are found by their /proc/<pid>/exe link. That matches only the real binary
# (never a shell whose command line merely mentions it), including a copy that
# was replaced while running ("... (deleted)").
set -u

unset LD_PRELOAD # started from inside MPC: don't load MPC's addins into the relay's shell
DIR=$(cd "$(dirname "$0")" && pwd)
BIN="$DIR/sidekick"
CONF="$DIR/sidekick.conf"
setting() { sed -n "s/^[[:space:]]*$1=\([^[:space:]#]*\).*/\1/p" "$CONF" 2>/dev/null | tail -n 1; }
BIND=$(setting bind)
PORT=$(setting port)
HTTPS=$(setting https)
FORCE_HTTPS=$(setting force_https)
BIND=${BIND:-127.0.0.1}
PORT=${SIDEKICK_PORT:-${PORT:-6740}}
TLS=""
[ "${HTTPS:-1}" = 0 ] || TLS="$DIR/tls" # this MPC's certificate authority (removed with the addin)
FORCE=""
[ -n "$TLS" ] && [ "${FORCE_HTTPS:-0}" = 1 ] && FORCE="-force-https"
LOG=/tmp/sidekick.log      # only without systemd-run
UNIT=mpc-sidekick-relay    # the relay's own transient systemd unit (in /run: nothing on disk)

pids() {
	for d in /proc/[0-9]*; do
		case "$(readlink "$d/exe" 2>/dev/null)" in
		"$BIN" | "$BIN (deleted)") echo "${d#/proc/}" ;;
		esac
	done
}

stop() {
	systemctl stop "$UNIT" 2>/dev/null
	p=$(pids)
	if [ -z "$p" ]; then
		echo "relay stopped"
		return 0
	fi
	kill $p 2>/dev/null
	i=0
	while [ -n "$(pids)" ] && [ "$i" -lt 5 ]; do
		sleep 1
		i=$((i + 1))
	done
	p=$(pids)
	[ -n "$p" ] && kill -9 $p 2>/dev/null
	echo "relay stopped"
}

# A relay still running a binary an upgrade replaced shows "(deleted)" on its exe link.
stale() {
	for p in $(pids); do
		case "$(readlink "/proc/$p/exe" 2>/dev/null)" in *" (deleted)") return 0 ;; esac
	done
	return 1
}

start() {
	if stale; then
		echo "relay binary was replaced: restarting it"
		stop
	fi
	if [ -n "$(pids)" ]; then
		echo "relay already running (pid $(echo $(pids)))"
		return 0
	fi
	# Its own unit, outside the MPC app's service: the app's restarts (and an uninstall's)
	# would otherwise kill it, and it has to outlive an uninstall to clean up after it.
	if command -v systemd-run >/dev/null 2>&1; then
		systemctl reset-failed "$UNIT" 2>/dev/null
		systemd-run --quiet --collect --unit="$UNIT" --description="MPC Sidekick relay" \
			"$BIN" -addr "$BIND:$PORT" ${TLS:+-tls "$TLS"} $FORCE
	else
		nohup "$BIN" -addr "$BIND:$PORT" ${TLS:+-tls "$TLS"} $FORCE >"$LOG" 2>&1 </dev/null &
	fi
	sleep 1
	if [ -n "$(pids)" ]; then
		echo "relay running on $BIND:$PORT (pid $(echo $(pids)))"
	else
		echo "relay failed to start:"
		logs
		return 1
	fi
}

logs() {
	if command -v journalctl >/dev/null 2>&1 && command -v systemd-run >/dev/null 2>&1; then
		journalctl -u "$UNIT" -o cat --no-pager -n 20 2>/dev/null
	elif [ -f "$LOG" ]; then
		tail -n 20 "$LOG"
	fi
}

status() {
	if [ -n "$(pids)" ]; then
		echo "relay running (pid $(echo $(pids)))"
	else
		echo "relay not running"
	fi
	logs
}

case "${1:-status}" in
start) start ;;
stop) stop ;;
restart) stop && start ;;
status) status ;;
password)
	# A lost page password: delete it (the relay notices; no restart needed).
	if [ "${2:-}" = reset ]; then
		rm -f "$DIR/auth.json" && echo "password removed: the page is open again"
	else
		echo "usage: $0 password reset" >&2
		exit 2
	fi
	;;
*)
	echo "usage: $0 start|stop|restart|status|password reset" >&2
	exit 2
	;;
esac
