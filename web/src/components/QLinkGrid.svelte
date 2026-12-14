<script lang="ts">
  import { live } from "../lib/live.svelte";
  import { bankOf, gridCell, knobCell } from "../lib/qlinkLayout";
  import { settings } from "../lib/settings.svelte";
  import QLinkCell from "./QLinkCell.svelte";

  // The MPC's Q-Link screen grid, with each bank outlined as a row or a column of it
  // (lib/qlinkLayout.ts). Or, with Settings > Q-Link layout on the knobs, every bank a column
  // in knob order, like the Live III's knobs. CSS lines are 1-based; the label track comes first.
  let knobs = $derived(settings.arrange === "knobs");
  let row = $derived(!knobs && live.layout === "row");
  /** Bank b's area: a grid row (A at the bottom) or column (A at the left), with its label. */
  const lane = (b: number) =>
    row ? `grid-row: ${4 - b}; grid-column: 1 / -1` : `grid-column: ${b + 1}; grid-row: 1 / -1`;
  const label = (b: number) => (row ? `grid-row: ${4 - b}; grid-column: 1` : `grid-row: 1; grid-column: ${b + 1}`);
  const cell = (i: number) => {
    const { row: r, col: c } = knobs ? knobCell(live.layout, i) : gridCell(i);
    return `grid-row: ${r + 1 + (row ? 0 : 1)}; grid-column: ${c + 1 + (row ? 1 : 0)}`;
  };
</script>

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
        live.bank === b ? "border-accent shadow-[inset_0_0_0_1px_var(--sk-accent)]" : "border-line",
      ]}
    ></div>
    <div style={label(b)} class={["lane-label z-10 self-center", row ? "px-1.5" : "pt-1"]}>
      {String.fromCharCode(65 + b)}
    </div>
  {/each}
  {#each Array.from({ length: 16 }, (_, i) => i) as i (i)}
    <div style={cell(i)} class="z-10 grid min-h-0 min-w-0 p-[3px] phone:p-0.5 short:p-0.5">
      <QLinkCell q={live.mpc?.qlinks?.[i]} index={i} onselect={() => live.selectBank(bankOf(live.layout, i))} />
    </div>
  {/each}
</div>
