<script lang="ts">
  import { live } from "../lib/live.svelte";

  // The MPC's LEARN button, as Q-Link Edit draws it: a squared label with a solid yellow ▼ part.
  // Off: yellow outline and text on dark. On: solid yellow, dark text. The ▼ opens its boxes:
  // Add and Range on their own, Toggle or Trigger (or neither).
  let open = $state(false);
  let root: HTMLDivElement | undefined = $state();
  const BOXES = [
    { box: "add", label: "Add" },
    { box: "range", label: "Range" },
    { box: "toggle", label: "Toggle" },
    { box: "trigger", label: "Trigger" },
  ] as const;
  function checked(box: (typeof BOXES)[number]["box"]) {
    const p = live.panel;
    if (box === "add") return p?.learn_add === true;
    if (box === "range") return p?.learn_range === true;
    return p?.learn_behaviour === box;
  }
  let canOptions = $derived(typeof live.panel?.learn_add === "boolean");
  // Turning LEARN off closes its menu.
  let wasLearning = false;
  $effect(() => {
    if (wasLearning && !live.learning) open = false;
    wasLearning = live.learning;
  });
  function outside(e: PointerEvent) {
    if (open && root && !root.contains(e.target as Node)) open = false;
  }
</script>

<svelte:window onpointerdown={outside} />

<div class="relative h-full" bind:this={root}>
  <div class={["flex h-full overflow-hidden rounded-[5px] border-2 border-learn-border", !live.canLearn && "opacity-40"]}>
    <button
      type="button"
      class={[
        "px-5 font-mpc text-[13px] font-bold tracking-wide uppercase",
        live.learning ? "bg-learn text-black" : "bg-learn-off-bg text-learn-off-fg",
      ]}
      title="The MPC's Q-Link LEARN: touch a control on the MPC, then tap a Q-Link here to map it"
      aria-pressed={live.learning}
      disabled={!live.canLearn}
      onclick={() => live.setLearn(!live.learning)}
    >
      Learn
    </button>
    <button
      type="button"
      class="flex w-9 items-center justify-center bg-learn text-black disabled:opacity-60"
      title="Learn options: Add, Range, Toggle, Trigger"
      aria-haspopup="menu"
      aria-expanded={open}
      disabled={!canOptions}
      onclick={() => (open = !open)}
    >
      <svg width="12" height="8" viewBox="0 0 12 8"><path d="M0 0h12L6 8z" fill="currentColor" /></svg>
    </button>
  </div>
  {#if open}
    <!-- The MPC's menu: a dark panel with a light border, square boxes, a red tick. -->
    <div
      role="menu"
      class="absolute bottom-full left-0 z-30 mb-0.5 w-52 overflow-hidden rounded-md border-2 border-[#cfcfcf] bg-[#2a2b2f] font-mpc shadow-xl"
    >
      {#each BOXES as { box, label } (box)}
        <button
          type="button"
          role="menuitemcheckbox"
          aria-checked={checked(box)}
          class="flex w-full items-center gap-5 border-b border-black/40 px-5 py-3 text-left text-[13px] font-bold tracking-wide text-[#ececec] uppercase last:border-b-0 active:bg-white/10"
          onclick={() => live.setLearnOption(box, !checked(box))}
        >
          <span class="relative size-7 shrink-0 rounded-[3px] border-2 border-[#9a9a9a]">
            {#if checked(box)}
              <svg class="absolute -top-1.5 -left-0.5 size-8" viewBox="0 0 24 24" aria-hidden="true"
                ><path d="M4 13l5 5L21 4" stroke="#e0283a" stroke-width="3.5" fill="none" stroke-linecap="round" /></svg
              >
            {/if}
          </span>
          {label}
        </button>
      {/each}
    </div>
  {/if}
</div>
