#!/usr/bin/env python3
"""Regression test of Sidekick's base use cases, on a real MPC (mise run mpc:test).

Drives the relay's own API (what the page sends) through an SSH tunnel to the MPC, so requests
come from the MPC itself (no pairing, no HTTPS-only redirect), and checks what Sidekick reports:

  * health: the relay answers, the controller script's state is fresh, the add-in reports, no popup;
  * Q-Link modes: every one of the 15, through the page's mode command, is reported back;
  * Q-Link banks: bank 1-4, next and previous (with wrap-around), reported back from the LEDs, in
    Screen mode (Volume, Pan and the Sends have one bank per 16 tracks: a small project has one);
  * Q-Link turns: one step up and back on the first Q-Link with a value, through the native route;
  * a fast hand: mode and bank changes mixed, a fraction of a second apart, ending where asked;
  * the add-in's own log for the test's run: any press it couldn't deliver fails the test;
  * nothing left behind: no popup (a stuck Q-Link overlay freezes the page), back in Screen, bank 1.

It changes the MPC's Q-Link mode and bank and nudges one value up and back. Exit status 0 when
everything passed. MPC_HOST is root@<mpc> (mise.local.toml).
"""
import json
import os
import random
import subprocess
import sys
import time
import urllib.request

HOST = os.environ.get("MPC_HOST", "")
PORT = 6749  # local end of the tunnel
BASE = f"http://localhost:{PORT}"
MODES = ["Volume", "Send 1", "Send 3", "Project 1", "Track", "Pad Scene", "MIDI", "Step Seq",
         "Pan", "Send 2", "Send 4", "Project 2", "Track FX", "Pad Param", "Screen"]  # 1-15, as modes.ts

failures = []
# Lines the add-in logs when a press or a switch didn't go through.
COMPLAINTS = ("didn't move", "didn't open", "not touching", "not queued", "is off", "isn't")


def check(ok, what):
    print(("  ok    " if ok else "  FAIL  ") + what)
    if not ok:
        failures.append(what)
    return ok


def get_state():
    with urllib.request.urlopen(BASE + "/state", timeout=5) as r:
        return json.load(r)


def cmd(action, **args):
    body = "&".join([f"a={action}"] + [f"{k}={v}" for k, v in args.items()]).encode()
    req = urllib.request.Request(BASE + "/cmd", data=body, headers={
        "X-Sidekick": "1", "Content-Type": "application/x-www-form-urlencoded"})
    with urllib.request.urlopen(req, timeout=5) as r:
        return r.status


def wait_for(pred, timeout=3.0):
    """Polls /state until pred(state) is true; returns the last state and whether it held."""
    end = time.time() + timeout
    while True:
        s = get_state()
        if pred(s):
            return s, True
        if time.time() > end:
            return s, False
        time.sleep(0.1)


def panel(s):
    return s.get("panel") or {}


def popup(s):
    return (s.get("state") or {}).get("popup")


def main():
    if not HOST:
        sys.exit("MPC_HOST is not set (mise.local.toml: root@<mpc>)")
    tunnel = subprocess.Popen(["ssh", "-N", "-o", "ExitOnForwardFailure=yes",
                               "-L", f"{PORT}:127.0.0.1:6740", HOST])
    try:
        for _ in range(50):
            try:
                get_state()
                break
            except OSError:
                time.sleep(0.2)
        started = time.strftime("%Y-%m-%d %H:%M:%S", time.gmtime(time.time() - 1))
        run()
        print("the add-in's log")
        log = subprocess.run(["ssh", HOST, f"TZ=UTC journalctl -u acvs --no-pager --since '{started}'"],
                             capture_output=True, text=True).stdout
        bad = [l.split("MpcSidekick-panel: ", 1)[-1] for l in log.splitlines()
               if "MpcSidekick-panel" in l and any(w in l for w in COMPLAINTS)]
        check(not bad, f"no undelivered presses or blocked switches ({len(bad)} lines)")
        for l in bad[:8]:
            print("        " + l)
        check(" SEGV" not in log and "code=dumped" not in log, "MPC didn't crash")
    finally:
        tunnel.terminate()
    print()
    if failures:
        print(f"{len(failures)} failed:")
        for f in failures:
            print("  - " + f)
        sys.exit(1)
    print("all passed")


def run():
    print("health")
    s, _ = wait_for(lambda s: s.get("age_ms") is not None and s["age_ms"] < 2500, 8)  # just after a start: a moment
    check(s.get("age_ms") is not None and s["age_ms"] < 2500, f"script state is fresh (age {s.get('age_ms')} ms)")
    p = panel(s)
    check(bool(p), "the add-in reports (panel.json)")
    check(p.get("can_select_mode") is True, "mode switching is available")
    check(p.get("mode_exact") is True, "the mode is MPC's own (exact, MPC OS 3.11)")
    check(p.get("can_select_bank") is True, "bank switching is available")
    check(not popup(s), f"no popup open ({popup(s)!r})")
    screen = (s.get("state") or {}).get("mode")
    check(screen == "Main Mode", f"the MPC is on its Main screen (the bank and turn checks expect it; got {screen!r})")
    if failures:
        return

    print("Q-Link modes")
    for m in range(1, 16):
        check(cmd(f"mode-{m}") == 200, f"mode-{m} accepted")
        s, ok = wait_for(lambda s: panel(s).get("mode") == m)
        check(ok, f"{MODES[m - 1]} reported (got {panel(s).get('mode')})")
        want = "column" if MODES[m - 1] in ("Project 1", "Project 2", "Track", "Track FX") else "row"  # Main screen: rows
        s, ok = wait_for(lambda s: panel(s).get("bank_layout") == want)
        check(ok, f"{MODES[m - 1]} has {want} banks, read from MPC (got {panel(s).get('bank_layout')})")
        check(not popup(s), f"no popup after {MODES[m - 1]} ({popup(s)!r})")

    print("Q-Link banks (in Screen mode: Volume, Pan and the Sends page by track, one bank per 16 tracks)")
    cmd("mode-15")
    wait_for(lambda s: panel(s).get("mode") == 15)
    for b in (1, 2, 3, 4, 2, 1):
        cmd(f"bank-{b}")
        s, ok = wait_for(lambda s: panel(s).get("bank") == b)
        check(ok, f"bank {b} reported (got {panel(s).get('bank')})")
    for action, want in (("bank-next", 2), ("bank-next", 3), ("bank-prev", 2), ("bank-prev", 1), ("bank-prev", 4), ("bank-next", 1)):
        cmd(action)
        s, ok = wait_for(lambda s: panel(s).get("bank") == want)
        check(ok, f"{action} -> bank {want} (got {panel(s).get('bank')})")
    s, ok = wait_for(lambda s: not popup(s), 2)
    check(ok, f"no popup after the bank presses ({popup(s)!r})")

    print("Q-Link turn")
    cmd("mode-15")
    s, _ = wait_for(lambda s: panel(s).get("mode") == 15)
    qs = (s.get("state") or {}).get("qlinks") or []
    q = next((i for i, x in enumerate(qs) if x.get("n") and isinstance(x.get("p"), (int, float)) and 0.05 < x["p"] < 0.95), None)
    if check(q is not None, "a Q-Link with a value to nudge"):
        before = qs[q]["p"]
        cmd("turn", q=q, n=3)
        s, ok = wait_for(lambda s: (s["state"]["qlinks"][q].get("p") or 0) != before)
        check(ok, f"Q-Link {q + 1} ({qs[q]['n']}) moved up")
        cmd("turn", q=q, n=-3)
        s, ok = wait_for(lambda s: abs((s["state"]["qlinks"][q].get("p") or 0) - before) < 0.02)
        check(ok, f"Q-Link {q + 1} back where it was")

    print("step sequencer bars (Previous / Next; the edited bar is read from MPC's step sequencer)")
    ss = panel(get_state()).get("step_seq") or {}
    check(ss.get("bar") and ss.get("pages"), f"the bar and page are known before anything moves them ({ss})")
    cmd("mode-8")
    wait_for(lambda s: panel(s).get("mode") == 8)
    for action in ("page-next", "page-next", "page-prev", "page-prev"):
        check(cmd(action) == 200, f"{action} accepted")
        s, ok = wait_for(lambda s: bool(panel(s).get("step_seq")), 2)
        check(ok, f"the edited bar is reported ({panel(s).get('step_seq')})")
    s, ok = wait_for(lambda s: (panel(s).get("step_seq") or {}).get("bar") == 1, 2)
    check(ok, f"back on bar 1 (two forward, two back; {panel(s).get('step_seq')})")
    s, ok = wait_for(lambda s: not popup(s), 2)
    check(ok and panel(s).get("mode") == 8, f"still Step Seq, no popup (mode {panel(s).get('mode')}, {popup(s)!r})")

    print("Q-Link Learn (Project 1)")
    cmd("mode-4")
    wait_for(lambda s: panel(s).get("mode") == 4)
    check(isinstance(panel(s).get("learn"), bool), f"the learn state is reported ({panel(s).get('learn')!r})")
    for action, want in (("learn-on", True), ("learn-off", False)):
        cmd(action)
        s, ok = wait_for(lambda s: panel(s).get("learn") is want, 3)
        check(ok, f"{action} -> learn {want} (got {panel(s).get('learn')!r})")

    print("a fast hand")
    random.seed(5)
    last_mode = last_bank = None
    for i in range(24):
        if i % 2 == 0:  # modes with 4 Q-Link banks whatever the project: Screen, Track
            last_mode = random.choice([15, 5])
            cmd(f"mode-{last_mode}")
        else:
            last_bank = random.randint(1, 4)
            cmd(f"bank-{last_bank}")
        time.sleep(0.25)
    for m in random.sample(range(1, 16), 8):  # every kind of mode, back to back
        cmd(f"mode-{m}")
        time.sleep(0.2)
    cmd(f"mode-{last_mode}")
    s, ok = wait_for(lambda s: panel(s).get("mode") == last_mode and panel(s).get("bank") == last_bank, 6)
    check(ok, f"ends on mode {last_mode}, bank {last_bank} (got mode {panel(s).get('mode')}, bank {panel(s).get('bank')})")
    for i in range(8):
        cmd("bank-prev" if i % 3 else "bank-next")
        time.sleep(0.3)
    s, ok = wait_for(lambda s: not popup(s), 3)
    check(ok, f"no popup after the fast hand ({popup(s)!r})")

    print("left as found")
    cmd("bank-1")
    s, _ = wait_for(lambda s: panel(s).get("bank") == 1 and panel(s).get("mode") == 15)
    check(panel(s).get("mode") == 15 and panel(s).get("bank") == 1, "Screen mode, bank 1")
    check(not popup(s), f"no popup at the end ({popup(s)!r})")


if __name__ == "__main__":
    main()
