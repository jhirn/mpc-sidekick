<script lang="ts">
  import { live } from "../lib/live.svelte";
  import { settings } from "../lib/settings.svelte";
  import QLinkCell from "./QLinkCell.svelte";

  // Banks group sequential Q-Links (1-4, 5-8, ...). Columns: A leftmost. Rows: A at the bottom.
  let rows = $derived(settings.layout === "rows");
  let order = $derived(rows ? [3, 2, 1, 0] : [0, 1, 2, 3]);
</script>

<div
  class="grid min-h-0 flex-1 gap-1.5 phone:min-h-min phone:gap-[3px] short:min-h-min short:gap-[3px]"
  class:grid-cols-4={!rows}
  class:grid-rows-4={rows}
>
  {#each order as bank (bank)}
    <div
      class={[
        "grid min-h-0 min-w-0 gap-1 rounded-[10px] border bg-panel p-[3px] phone:min-h-min phone:gap-0.5 phone:rounded-[7px] phone:p-0.5 short:min-h-min short:gap-0.5 short:rounded-[7px] short:p-0.5",
        rows ? "lane-rows" : "lane-cols",
        live.bank === bank ? "border-accent shadow-[inset_0_0_0_1px_var(--sk-accent)]" : "border-line",
      ]}
    >
      <div class={["lane-label", rows && "self-center px-1.5 whitespace-nowrap"]}>
        {String.fromCharCode(65 + bank)}
      </div>
      {#each [0, 1, 2, 3] as k (k)}
        {@const i = bank * 4 + k}
        <QLinkCell q={live.mpc?.qlinks?.[i]} onselect={() => live.selectBank(bank)} />
      {/each}
    </div>
  {/each}
</div>
