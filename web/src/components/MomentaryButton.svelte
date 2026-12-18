<script lang="ts">
  import { live } from "../lib/live.svelte";

  // The MPC's MOMENTARY button, as Q-Link Edit draws it: a white-outlined label with a grey ▼ part.
  // For the Q-Link Learn assigns to. On: what the Q-Link does when it's let go, back to its
  // minimum or back to where it was (the ▼ picks which). Off: it stays where it's left.
  let open = $state(false);
  let root: HTMLDivElement | undefined = $state();
  let last = $state<1 | 2>(2); // what the button turns on: the last choice
  // MPC's values: 2 go to minimum, 1 go to previous (checked against its own menu).
  const CHOICES = [
    { v: 2, label: "Go to minimum" },
    { v: 1, label: "Go to previous" },
  ] as const;
  let on = $derived((live.momentary ?? 0) > 0);
  let usable = $derived(live.momentary !== null);
  $effect(() => {
    if (live.momentary === 1 || live.momentary === 2) last = live.momentary;
  });
  // Turning Momentary off closes its menu.
  let wasOn = false;
  $effect(() => {
    if (wasOn && !on) open = false;
    wasOn = on;
  });
  function outside(e: PointerEvent) {
    if (open && root && !root.contains(e.target as Node)) open = false;
  }
</script>

<svelte:window onpointerdown={outside} />

<div class="relative h-full" bind:this={root}>
  <div
    class={[
      "flex h-full overflow-hidden rounded-[5px] border-2",
      usable ? "border-fg" : "border-dashed border-fg/30 [&>button]:bg-transparent [&>button]:text-fg/30",
    ]}
  >
    <button
      type="button"
      class={["px-4 font-mpc text-[13px] font-bold tracking-wide uppercase", on ? "bg-white text-black" : "bg-transparent text-fg"]}
      title={live.learnTarget === null
        ? "Tap a Q-Link first"
        : `Momentary for Q-Link ${live.learnTarget + 1}: on release, ${last === 2 ? "go to its minimum" : "go back to where it was"}`}
      aria-pressed={on}
      disabled={!usable}
      onclick={() => live.setMomentary(on ? 0 : last)}
    >
      Momentary
    </button>
    <button
      type="button"
      class="flex w-9 items-center justify-center bg-[#c8c8cc] text-black disabled:opacity-60"
      title="On release: go to minimum, or go to previous"
      aria-haspopup="menu"
      aria-expanded={open}
      disabled={!usable}
      onclick={() => (open = !open)}
    >
      <svg width="12" height="8" viewBox="0 0 12 8"><path d="M0 0h12L6 8z" fill="currentColor" /></svg>
    </button>
  </div>
  {#if open}
    <div
      role="menu"
      class="absolute bottom-full left-0 z-30 mb-0.5 w-56 overflow-hidden rounded-md border-2 border-[#cfcfcf] bg-[#2a2b2f] font-mpc shadow-xl"
    >
      <div class="border-b border-black/40 px-5 py-2 text-[11px] font-bold tracking-wide text-[#9a9a9a] uppercase">On release</div>
      {#each CHOICES as { v, label } (v)}
        <button
          type="button"
          role="menuitemradio"
          aria-checked={live.momentary === v}
          class="flex w-full items-center gap-5 border-b border-black/40 px-5 py-3 text-left text-[13px] font-bold tracking-wide text-[#ececec] uppercase last:border-b-0 active:bg-white/10"
          onclick={() => {
            // The menu stays open, as on the MPC; a tap outside closes it.
            last = v;
            live.setMomentary(live.momentary === v ? 0 : v);
          }}
        >
          <span class="relative size-7 shrink-0 rounded-[3px] border-2 border-[#9a9a9a]">
            {#if live.momentary === v}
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
