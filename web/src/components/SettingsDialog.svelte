<script lang="ts">
  import { live } from "../lib/live.svelte";
  import { settings, type Theme } from "../lib/settings.svelte";
  const secure = location.protocol === "https:";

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
  {#if live.https}
  <div class={row}>
    <span
      >Secure connection<small class="block text-xs text-dim"
        >{secure ? "This page uses HTTPS." : "This page uses plain HTTP; HTTPS is needed to keep the screen awake."} Trust
        this MPC's certificate to stop the browser's warning (see the README).</small
      ></span
    >
    <div class="flex flex-col items-end gap-1.5 justify-self-end">
      {#if !secure}<a class="rounded-lg border border-line px-3 py-1.5 text-[13px] text-fg" href={`https://${location.host}/`}>Open over HTTPS</a>{/if}
      <a class="rounded-lg border border-line px-3 py-1.5 text-[13px] text-fg" href="/ca.crt" download="mpc-sidekick-ca.crt">Install certificate</a>
    </div>
  </div>
  {/if}
  <p class="mt-4 border-t border-line pt-3 text-xs text-dim">
    Running {document.documentElement.dataset.app === "home" ? "as a Home Screen app" : "in the browser"}
  </p>
</dialog>
