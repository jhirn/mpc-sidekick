#!/bin/sh
# Control the sidekick relay ON the MPC: sh relay.sh start|stop|restart|status
# Installed next to the binary as relay.sh in the addin folder (/data/mpc-addins/sidekick).
# The controller script starts it when MPC loads the script. Address and port come from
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
BIND=${BIND:-127.0.0.1}
PORT=${SIDEKICK_PORT:-${PORT:-6740}}
LOG=/tmp/sidekick.log

pids() {
	for d in /proc/[0-9]*; do
		case "$(readlink "$d/exe" 2>/dev/null)" in
		"$BIN" | "$BIN (deleted)") echo "${d#/proc/}" ;;
		esac
	done
}

stop() {
	p=$(pids)
	if [ -z "$p" ]; then
		echo "relay not running"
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
	nohup "$BIN" -addr "$BIND:$PORT" >"$LOG" 2>&1 </dev/null &
	sleep 1
	if [ -n "$(pids)" ]; then
		echo "relay running on $BIND:$PORT (pid $(echo $(pids)))"
	else
		echo "relay failed to start:"
		cat "$LOG"
		return 1
	fi
}

status() {
	if [ -n "$(pids)" ]; then
		echo "relay running (pid $(echo $(pids)))"
	else
		echo "relay not running"
	fi
	[ -f "$LOG" ] && tail -n 20 "$LOG"
}

case "${1:-status}" in
start) start ;;
stop) stop ;;
restart) stop && start ;;
status) status ;;
*)
	echo "usage: $0 start|stop|restart|status" >&2
	exit 2
	;;
esac
