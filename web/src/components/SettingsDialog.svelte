<script lang="ts">
  import { live } from "../lib/live.svelte";
  import { settings, type Layout, type Theme } from "../lib/settings.svelte";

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
    Demo mode
    <input type="checkbox" class="size-5 justify-self-end accent-accent phone:justify-self-start" checked={live.demo} onchange={(e) => live.setDemo(e.currentTarget.checked)} />
  </label>
  <label class={row}>
    Q-Link banks
    <select class={select} value={settings.layout} onchange={(e) => settings.setLayout(e.currentTarget.value as Layout)}>
      <option value="columns">Banks as columns</option>
      <option value="rows">Banks as rows</option>
    </select>
  </label>
  <label class={row}>
    Color theme
    <select class={select} value={settings.theme} onchange={(e) => settings.setTheme(e.currentTarget.value as Theme)}>
      <option value="retro">Retro</option>
      <option value="black">Black</option>
    </select>
  </label>
</dialog>
