<script lang="ts">
  import { onMount } from "svelte";
  import { settings, type Arrange, type Theme } from "../lib/settings.svelte";

  let tab = $state<"general" | "pairing">("general");
  const TABS = [
    ["general", "General"],
    ["pairing", "Pairing"],
  ] as const;

  // Pairing (sidekick.conf pairing=1): whether this browser is paired, unpairing it, and
  // whether every MPC reboot unpairs everyone.
  let paired = $state(false);
  let forgetOnReboot = $state(false);
  onMount(async () => {
    try {
      const r = await fetch("/pair", { cache: "no-store" });
      if (!r.ok) return;
      const p = (await r.json()) as { paired: boolean; forget_on_reboot: boolean };
      paired = p.paired;
      forgetOnReboot = p.forget_on_reboot;
    } catch {}
  });
  async function setForgetOnReboot(e: Event & { currentTarget: HTMLInputElement }) {
    const on = e.currentTarget.checked;
    if (on && !confirm("Every device, this one included, is unpaired now and needs a new code from the MPC. Turn it on?")) {
      e.currentTarget.checked = false;
      return;
    }
    await fetch("/pair/settings", { method: "POST", body: new URLSearchParams({ forget: on ? "1" : "0" }) }).catch(() => {});
    if (on) location.reload(); // unpaired: back to the pairing screen
    else forgetOnReboot = false;
  }
  async function unpair() {
    await fetch("/pair/forget", { method: "POST" }).catch(() => {});
    location.reload();
  }

  let dialog: HTMLDialogElement;
  export function open() {
    dialog.showModal();
  }
  const row = "my-2.5 grid min-h-10 grid-cols-[minmax(0,1fr)_minmax(130px,1fr)] items-center gap-3 phone:grid-cols-1 phone:gap-1.5";
  const select = "min-h-10 w-full min-w-0 rounded-lg border border-line bg-bg px-2 py-1.5 text-fg";
</script>

<dialog
  bind:this={dialog}
  class="m-auto max-h-[calc(100dvh-env(safe-area-inset-top)-env(safe-area-inset-bottom)-16px)] w-[min(420px,calc(100vw-24px))] overflow-y-auto overscroll-contain rounded-[14px] border border-line bg-panel p-[clamp(12px,3vw,20px)] text-fg"
>
  <div class="mb-3 flex items-center justify-between gap-4 border-b border-line pb-3">
    <h2 class="text-xl leading-tight font-semibold">Settings</h2>
    {#if paired}
      <nav class="flex rounded-lg border border-line p-0.5" aria-label="Settings sections">
        {#each TABS as [id, name] (id)}
          <button
            type="button"
            class={["rounded-md px-3 py-1 text-[13px] font-semibold", tab === id ? "bg-accent text-black" : "text-dim"]}
            aria-current={tab === id ? "page" : undefined}
            onclick={() => (tab = id)}>{name}</button
          >
        {/each}
      </nav>
    {/if}
    <button type="button" class="grid size-8 flex-none place-items-center rounded-lg border border-line bg-cell text-[22px] leading-none text-dim" aria-label="Close settings" onclick={() => dialog.close()}>&times;</button>
  </div>
  {#if tab === "general" || !paired}
    <label class={row}>
      Color theme
      <select class={select} value={settings.theme} onchange={(e) => settings.setTheme(e.currentTarget.value as Theme)}>
        <option value="retro">Retro</option>
        <option value="black">Black</option>
      </select>
    </label>
    <label class={row}>
      <span
        >Q-Link layout<small class="block text-xs text-dim"
          >Match software: as the MPC's screen shows them. 1x4 Column: each bank a column, knob 1 on top, like the Live III's knobs.</small
        ></span
      >
      <select class={select} value={settings.arrange} onchange={(e) => settings.setArrange(e.currentTarget.value as Arrange)}>
        <option value="screen">Match software</option>
        <option value="knobs">1x4 Column</option>
      </select>
    </label>
    <label class={row}>
      <span>Show overhead<small class="block text-xs text-dim">Sidekick's CPU use on the MPC, with the last minute graphed</small></span>
      <input type="checkbox" class="size-5 justify-self-end accent-accent" checked={settings.showOverhead} onchange={(e) => settings.setShowOverhead(e.currentTarget.checked)} />
    </label>
  {:else}
    <div class={row}>
      <span>Paired<small class="block text-xs text-dim">This device can use Sidekick. Unpairing it asks for a new code from the MPC.</small></span>
      <button type="button" class="justify-self-end rounded-lg border border-line px-3 py-1.5 text-[13px]" onclick={unpair}>Unpair</button>
    </div>
    <label class={row}>
      <span
        >Pair again after reboot<small class="block text-xs text-dim"
          >Every MPC reboot unpairs all devices, so each needs a new code. Turning it on unpairs them all now.</small
        ></span
      >
      <input type="checkbox" class="size-5 justify-self-end accent-accent" checked={forgetOnReboot} onchange={setForgetOnReboot} />
    </label>
  {/if}
</dialog>
