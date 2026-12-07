<script lang="ts">
  import { live } from "../lib/live.svelte";
  import { modeName } from "../lib/modes";
  import ModeIcon from "./ModeIcon.svelte";

  // The MPC's overlay reads in rows of two: Volume | Pan, Send 1 | Send 2, ...
  const ORDER = [1, 9, 2, 10, 3, 11, 4, 12, 5, 13, 6, 14, 7, 15, 8];
  const LONG: Record<number, string> = { 13: "Track FX Rack", 14: "Pad Parameter", 8: "Step Sequencer" };
</script>

<aside
  class="flex min-h-0 w-[clamp(230px,28vw,340px)] flex-none flex-col gap-1.5 rounded-[10px] border border-line bg-panel p-1.5 portrait:w-auto short:w-[96px] short:p-[3px]"
  aria-label="Q-Link mode"
>
  <div class="lane-label">Q-Link Mode</div>
  <div class="grid min-h-0 flex-1 grid-cols-2 auto-rows-fr gap-x-2 gap-y-1 portrait:flex-none portrait:grid-cols-4 portrait:auto-rows-[40px] phone:auto-rows-[52px] phone:gap-1">
    {#each ORDER as m (m)}
      {@const active = live.mode === m}
      <button
        type="button"
        class={[
          "flex min-h-0 min-w-0 items-center gap-2.5 rounded-md px-1.5 text-left text-[clamp(12px,1.25vw,15px)] text-fg portrait:text-[15px] disabled:cursor-default phone:flex-col phone:justify-center phone:gap-1 phone:px-0.5 phone:text-center phone:text-[10px] short:justify-center short:px-0.5",
          active ? "bg-mode-active" : "enabled:active:bg-cell-hi",
        ]}
        disabled={!live.canSelectMode}
        aria-pressed={active}
        title={live.canSelectMode ? `Switch the MPC's Q-Link mode to ${LONG[m] ?? modeName(m)}` : "Mode switching needs the panel add-in"}
        onclick={() => live.selectMode(m)}
      >
        <span class={["aspect-square h-[min(70%,40px)] flex-none phone:h-6 short:h-[min(80%,24px)]", !live.canSelectMode && !active && "opacity-60"]}>
          <ModeIcon mode={m} />
        </span>
        <span class="min-w-0 truncate portrait:hidden short:sr-only">{modeName(m)}</span>
        <span class="hidden min-w-0 truncate portrait:inline phone:hidden">{LONG[m] ?? modeName(m)}</span>
        <span class="hidden min-w-0 truncate phone:inline">{modeName(m)}</span>
      </button>
    {/each}
  </div>
</aside>
