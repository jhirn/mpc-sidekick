<script lang="ts">
  import { live } from "../lib/live.svelte";
  import { bankOf, gridCell, isRows, knobCell, neighbor, type Direction } from "../lib/qlinkLayout";
  import { settings } from "../lib/settings.svelte";
  import QLinkCell from "./QLinkCell.svelte";

  // The MPC's Q-Link screen grid, with each bank outlined as a row or a column of it
  // (lib/qlinkLayout.ts). Or, with Settings > Q-Link layout on the knobs, every bank a column
  // in knob order, like the Live III's knobs. CSS lines are 1-based; the label track comes first.
  let knobs = $derived(settings.arrange === "knobs");
  let row = $derived(!knobs && isRows(live.layout));
  /** Bank b's area: a grid row (A at the bottom, or on top) or column (A at the left), with its label. */
  const line = (b: number) => (live.layout === "row-down" ? b + 1 : 4 - b);
  const lane = (b: number) =>
    row ? `grid-row: ${line(b)}; grid-column: 1 / -1` : `grid-column: ${b + 1}; grid-row: 1 / -1`;
  const label = (b: number) => (row ? `grid-row: ${line(b)}; grid-column: 1` : `grid-row: 1; grid-column: ${b + 1}`);
  const at = (i: number) => (knobs ? knobCell(live.layout, i) : gridCell(i));
  const cell = (i: number) => {
    const { row: r, col: c } = at(i);
    return `grid-row: ${r + 1 + (row ? 0 : 1)}; grid-column: ${c + 1 + (row ? 1 : 0)}`;
  };

  // Keyboard: Shift + arrows pick a Q-Link (and its bank, as a tap does), arrows turn it like
  // a drag: up/down coarse (COARSE knob steps), left/right one step. Escape lets go.
  const COARSE = 5;
  const DIRS: Record<string, Direction> = { ArrowUp: "up", ArrowDown: "down", ArrowLeft: "left", ArrowRight: "right" };
  function key(e: KeyboardEvent) {
    if (e.metaKey || e.ctrlKey || e.altKey || e.defaultPrevented) return;
    const t = e.target as HTMLElement | null;
    if (t?.closest("input, textarea, select, [contenteditable], dialog[open]")) return;
    if (e.key === "Escape") {
      live.focused = null;
      return;
    }
    const dir = DIRS[e.key];
    if (!dir) return;
    e.preventDefault();
    const start = live.focused ?? (live.bank !== null ? bankFirst(live.bank) : 0);
    if (e.shiftKey || live.focused === null) {
      // The first press only shows which Q-Link the arrows work on.
      const next = live.focused !== null ? neighbor(at, start, dir) : start;
      live.focused = next;
      if (!live.learning) live.learnTarget = next;
      if (bankOf(live.layout, next) !== live.bank) live.selectBank(bankOf(live.layout, next));
      return;
    }
    const n = dir === "up" ? COARSE : dir === "down" ? -COARSE : dir === "right" ? 1 : -1;
    if (live.mpc?.qlinks?.[live.focused!]?.n) live.turnQlink(live.focused!, n);
  }
  /** Bank b's first Q-Link. */
  const bankFirst = (b: number) => Array.from({ length: 16 }, (_, i) => i).find((i) => bankOf(live.layout, i) === b) ?? 0;
</script>

<svelte:window onkeydown={key} />

<div
  class={[
    "grid min-h-0 flex-1 gap-1.5 phone:min-h-min phone:gap-[3px] short:min-h-min short:gap-[3px]",
    row ? "qgrid-row" : "qgrid-column",
  ]}
>
  {#each [0, 1, 2, 3] as b (b)}
    <div
      style={lane(b)}
      class={[
        "pointer-events-none rounded-[10px] border bg-panel phone:rounded-[7px] short:rounded-[7px]",
        // The active bank: a 2px outline (only the picked tile turns yellow while learning).
        live.bank === b ? "border-accent shadow-[inset_0_0_0_2px_var(--sk-accent)]" : "border-line",
      ]}
    ></div>
    <div style={label(b)} class={["lane-label z-10 self-center short:hidden", row ? "px-1.5" : "pt-1"]}>
      {String.fromCharCode(65 + b)}
    </div>
  {/each}
  {#each Array.from({ length: 16 }, (_, i) => i) as i (i)}
    <div style={cell(i)} data-qlink={i} class="z-10 grid min-h-0 min-w-0 p-[3px] phone:p-0.5 short:p-0.5">
      <QLinkCell
        q={live.mpc?.qlinks?.[i]}
        index={i}
        focused={live.focused === i || (live.showsTarget && live.learnTarget === i)}
        onselect={() => {
          if (live.focused !== null) live.focused = i;
          if (live.learning) live.touchQlink(i);
          else {
            live.learnTarget = i; // the Q-Link Momentary is for
            live.selectBank(bankOf(live.layout, i));
          }
        }}
      />
    </div>
  {/each}
</div>
