# Hardware checklist

Things only the real MPC can answer. Results below are from an **MPC Live III on MPC OS
3.10.1.12** (2026-12-04).

| # | Question | How to check | Result |
|---|---|---|---|
| 1 | Does the relay run? | `mise run deploy:relay`, open `https://mpc-live-iii:6740` | **Yes** |
| 2 | Is the salt right? | `mise run mpc:verify-salt` | **Yes** (from the 3.10.0.49 Gen2 image) |
| 3 | Which port does the script bind to? | `mise run mpc:ports`, set `SIDEKICK_MIDI_PORT` | **None** — loads with no `input=`/`output=` lines |
| 4 | Does the script load? | `mise run mpc:logs` shows `MpcSidekick: loaded` | **Yes**: `loaded; bridge=true qlinks=true` |
| 5 | Does the file bridge load? | Same log line: `bridge=true` | **Yes**, inside the MPC app. `/dev/shm` is a shared mount, so the relay sees the script's writes |
| 6 | Do names and values match the MPC screen? | Compare the page with the screen in Mixer, Program and FX modes | Main Mode names/values look right (TRACK LEVEL, PLAYHEAD, SWING…); spot-check other modes |
| 7 | Does bank grouping match the knobs? | Confirm Bank A contains Q1–Q4, then check B–D; in row mode A is at the bottom | |
| 8b | Can Sidekick switch the Q-Link mode? | With the panel add-in: tap modes in the mode panel, watch the MPC and the Q-Link names | **Yes** (2026-12-07, 3.10.1.12): Volume, Send 2 and Screen switched and confirmed; the page highlights the active mode |
| 8 | Can Sidekick switch the MPC's active Q-Link bank? | With the panel add-in: Bank ▶ / ◀ Bank and tapping each column, watch the bank LEDs | **Yes, via the panel add-in** (2026-12-07, 3.10.1.12): next, prev (Shift) and direct select all land; the page highlight follows the MPC's bank LEDs, including changes made on the MPC |
| 9 | Does New Track work? | Button; log shows `CreateTrack() -> …` | |
| 10 | Can two scripts share one device port? | Bind to the same port as another script | |
| 11 | Update lag after switching screens? | By eye; the tick is 50 ms | Live (`age_ms` ~200 ms over Wi-Fi) |
| 12 | What does a tick cost? | `mise run mpc:logs` shows `perf: N/200 ticks over half the budget` | The meter now reads **thread CPU** (via the bridge), not wall-clock: MPC CPU is ~2%, so ticks stay well under budget and the timer holds at 50 ms. (Wall-clock was ~45 ms, mostly the low-priority thread being descheduled, which used to trigger a needless back-off to 100 ms.) |
| 13 | What does the relay cost? | `ssh root@mpc-live-iii top -b -n 1 \| grep sidekick` | ~0% CPU idle |
| 14 | Does the bank highlight follow the last-touched Q-Link? | Touch a Q-Link in each bank; check it remains highlighted after release in both layouts | **No touch-state API on device**: `IsTouched()` is missing; browser taps and observed value changes can still update the highlight |

If #5 is `bridge=false`, the next log line says why.
