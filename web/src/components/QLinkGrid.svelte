<script lang="ts">
  import { qlinkAt } from "../lib/layout";
  import { live } from "../lib/live.svelte";
  import QLinkCell from "./QLinkCell.svelte";

  // One column per bank, A leftmost, its Q-Links in physical knob order (top knob first).
  // Which Q-Links those are depends on the mode's layout (lib/layout.ts).
</script>

<div class="grid min-h-0 flex-1 grid-cols-4 gap-1.5 phone:min-h-min phone:gap-[3px] short:min-h-min short:gap-[3px]">
  {#each [0, 1, 2, 3] as bank (bank)}
    <div
      class={[
        "grid min-h-0 min-w-0 gap-1 rounded-[10px] border bg-panel p-[3px] lane-cols phone:min-h-min phone:gap-0.5 phone:rounded-[7px] phone:p-0.5 short:min-h-min short:gap-0.5 short:rounded-[7px] short:p-0.5",
        live.bank === bank ? "border-accent shadow-[inset_0_0_0_1px_var(--sk-accent)]" : "border-line",
      ]}
    >
      <div class="lane-label">{String.fromCharCode(65 + bank)}</div>
      {#each [0, 1, 2, 3] as k (k)}
        {@const i = qlinkAt(live.layout, bank, k)}
        <QLinkCell q={live.mpc?.qlinks?.[i]} onselect={() => live.selectBank(bank)} />
      {/each}
    </div>
  {/each}
</div>
