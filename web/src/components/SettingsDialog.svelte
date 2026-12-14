<script lang="ts">
  import { onMount } from "svelte";
  import { settings, type Theme } from "../lib/settings.svelte";

  // Pairing (sidekick.conf pairing=1): whether this browser is paired, and unpairing it.
  let paired = $state(false);
  onMount(async () => {
    try {
      const r = await fetch("/pair", { cache: "no-store" });
      paired = r.ok && ((await r.json()) as { paired: boolean }).paired;
    } catch {}
  });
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
  <div class="mb-4 flex items-start justify-between gap-4 border-b border-line pb-3">
    <div>
      <h2 class="text-xl leading-tight font-semibold">Settings</h2>
      <p class="mt-1 text-xs text-dim">Display and behavior</p>
    </div>
    <button type="button" class="grid size-8 flex-none place-items-center rounded-lg border border-line bg-cell text-[22px] leading-none text-dim" aria-label="Close settings" onclick={() => dialog.close()}>&times;</button>
  </div>
  <label class={row}>
    Color theme
    <select class={select} value={settings.theme} onchange={(e) => settings.setTheme(e.currentTarget.value as Theme)}>
      <option value="retro">Retro</option>
      <option value="black">Black</option>
    </select>
  </label>
  <label class={row}>
    <span>Show overhead<small class="block text-xs text-dim">Sidekick's CPU use on the MPC, with the last minute graphed</small></span>
    <input type="checkbox" class="size-5 justify-self-end accent-accent" checked={settings.showOverhead} onchange={(e) => settings.setShowOverhead(e.currentTarget.checked)} />
  </label>
  {#if paired}
    <div class={row}>
      <span>Paired<small class="block text-xs text-dim">This device can use Sidekick. Unpairing it asks for a new code from the MPC.</small></span>
      <button type="button" class="justify-self-end rounded-lg border border-line px-3 py-1.5 text-[13px]" onclick={unpair}>Unpair</button>
    </div>
  {/if}
  <p class="mt-4 border-t border-line pt-3 text-xs text-dim">
    Running {document.documentElement.dataset.app === "home" ? "as a Home Screen app" : "in the browser"}
  </p>
</dialog>
