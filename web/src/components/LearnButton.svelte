<script lang="ts">
  import { live } from "../lib/live.svelte";

  // The MPC's LEARN button, as Q-Link Edit draws it: a squared label with a solid yellow ▼ part.
  // Off: yellow outline and text on dark. On: solid yellow, dark text. The ▼ (learn types: Add,
  // Range, Toggle, Trigger) is drawn but doesn't open anything yet.
</script>

<div class={["flex h-full overflow-hidden rounded-[5px] border-2 border-learn", !live.canLearn && "opacity-40"]}>
  <button
    type="button"
    class={[
      "px-5 font-mpc text-[13px] font-bold tracking-wide uppercase",
      live.learning ? "bg-learn text-black" : "bg-black/60 text-learn",
    ]}
    title="The MPC's Q-Link LEARN: touch a control on the MPC, then tap a Q-Link here to map it"
    aria-pressed={live.learning}
    disabled={!live.canLearn}
    onclick={() => live.setLearn(!live.learning)}
  >
    Learn
  </button>
  <span class="flex w-9 items-center justify-center bg-learn text-black" aria-hidden="true">
    <svg width="12" height="8" viewBox="0 0 12 8"><path d="M0 0h12L6 8z" fill="currentColor" /></svg>
  </span>
</div>
