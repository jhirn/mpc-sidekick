# Hardware checklist

Things only the real MPC can answer. Record the firmware build and the result in each row
as you go.

| # | Question | How to check | Result |
|---|---|---|---|
| 1 | Does the relay run? | `mise run deploy:relay`, open `http://mpc-live-iii:6740` | |
| 2 | Is the salt right? | `mise run mpc:verify-salt` | |
| 3 | Which port does the script bind to? | `mise run mpc:ports`, set `SIDEKICK_MIDI_PORT` | None needed on 3.10.1.12: "Addin Restore" loads with no `input=`/`output=` lines |
| 4 | Does the script load? | `mise run mpc:logs` shows `MpcSidekick: loaded` | |
| 5 | Is Lua `io` available? | Same log line: `io=true` | **No.** `io` and `os` are nil ([open-mpc FINDINGS 35](https://github.com/open-mpc/mpc-controllers/blob/HEAD/docs/findings/FINDINGS.md)); `package.loadlib` works |
| 6 | Do names and values match the MPC screen? | Compare the page with the screen in Mixer, Program and FX modes | |
| 7 | Does the grid order match the knobs? | Turn Q1–Q16; flip *Settings → Q-Link order* if needed | |
| 8 | Does Prev/Next move tracks? | Buttons; log shows `cmd … next` | |
| 9 | Does New Track work? | Button; log shows `CreateTrack() -> …` | |
| 10 | Can two scripts share one device port? | Bind to the same port as another script | |
| 11 | Update lag after switching screens? | By eye; the tick is 50 ms | |
| 12 | What does a tick cost? | `mise run mpc:logs` shows `perf: tick avg … max …` every ~10 s. The script slows itself to 100/200 ms if ticks average over half their budget | |
| 13 | What does the relay cost? | `ssh root@mpc-live-iii top -b -n 1 \| grep sidekick` | |

If #5 is `io=false`, the file bridge can't work. Switch to the MIDI SysEx bridge in
[architecture.md → Ideas](architecture.md#ideas--next).
