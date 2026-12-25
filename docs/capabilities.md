# What Sidekick can do

By task, with the route used and how it's verified (tags as in [API-CONTRACT.md](API-CONTRACT.md)).
The HTTP calls work for any client, not just Sidekick's page. When several routes exist the
relay picks the best one available ([adapter-design.md](adapter-design.md)).

| Want to | Call | Route | Status |
|---|---|---|---|
| See all 16 Q-Links (names, values) | `GET /state`, `GET /events` | script reads `controlSurface.qlinks` | [dv] |
| Turn a Q-Link like its knob | `POST /cmd a=turn&q&n` | native binding on Sidekick's MIDI port → add-in's real knob → `Twist` | [dv] all three |
| Set a Q-Link to a position in its range | `POST /cmd a=pos&q&v` | native absolute binding | [dv] |
| See the Q-Link bank | `state.panel.bank` | add-in reads the bank LEDs | [dv] |
| Change the Q-Link bank | `POST /cmd a=bank-<1-4>`, `bank-next`, `bank-prev` | add-in injects the Q-Link button | [dv] |
| See the Q-Link mode | `state.panel.mode`, checked against the names | add-in (overlay touches) + names | [dv] |
| Change the Q-Link mode | `POST /cmd a=mode-<1-15>` | add-in: mode button (6 modes) or overlay tap (9 modes) | [dv] |
| Know how Q-Links are laid out | `state.panel.bank_layout`, [qlink-layouts.md](qlink-layouts.md) | add-in reads MPC's own (3.11); else the page guesses per mode and screen | [dv] |
| See the current screen, track, open popup | `state.mode`, `state.track`, `state.popup` | script | [dv] |
| Know which route is in use | `state.routes` | relay | [dv] |
| Press an MPC button (incl. XL-only) | not yet | `controlSurface.<name>.Press()` | [p0], see [controls-inventory.md](controls-inventory.md) |
| Open a screen by name | not yet | `engineMode.RequestModeChange` | [p0] |
| Track volume, pan, sends, mute, solo | not yet | `tracks.*` | [xv: OXI, OMC] |
| Create a track | no | `tracks.CreateTrack()` fails | [dv] ✗ |
| Level meters | no | no metering API | ✗ |

Limits and workarounds: [LIMITATIONS.md](LIMITATIONS.md).
