# Runs on the MPC (mise run mpc:qlink-probe). On each screen/mode, turn bank A's 2nd knob;
# prints whether the knob's bank is a row of numbers (row) or a grid column (column).
d=/dev/shm/mpc-sidekick
last=
while sleep 0.1; do
  t=$(sed -n 's/.*"touched_qlink":\([0-9]*\).*/\1/p' $d/state.json)
  [ -z "$t" ] && { last=; continue; }
  [ "$t" = "$last" ] && continue
  last=$t
  scr=$(sed -n 's/^{"mode":"\([^"]*\)".*/\1/p' $d/state.json)
  m=$(sed -n 's/.*"mode":\([0-9]*\).*/\1/p' $d/panel.json)
  b=$(sed -n 's/.*"bank":\([0-9]\).*/\1/p' $d/panel.json)
  b=$((b - 1))
  r=ambiguous
  [ $((t / 4)) = $b ] && [ $((t % 4)) != $b ] && r=row
  [ $((t % 4)) = $b ] && [ $((t / 4)) != $b ] && r=column
  echo "mode $m  screen \"$scr\"  bank $(printf "\\$(printf %o $((65 + b)))")  Q-Link $((t + 1))  -> $r"
done
