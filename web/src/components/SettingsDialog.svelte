<script lang="ts">
  import { live } from "../lib/live.svelte";
  import { settings, type Theme } from "../lib/settings.svelte";
  import CertHelp from "./CertHelp.svelte";
  import PasswordSettings from "./PasswordSettings.svelte";
  const secure = location.protocol === "https:";

  let dialog: HTMLDialogElement;
  export function open() {
    dialog.showModal();
  }
  let tab = $state<"general" | "security">("general");
  const TABS = [
    ["general", "General"],
    ["security", "Security"],
  ] as const;
  const row = "my-2.5 grid min-h-10 grid-cols-[minmax(0,1fr)_minmax(130px,1fr)] items-center gap-3 phone:grid-cols-1 phone:gap-1.5";
  const select = "min-h-10 w-full min-w-0 rounded-lg border border-line bg-bg px-2 py-1.5 text-fg";
  const button = "rounded-lg border border-line px-3 py-1.5 text-[13px] text-fg";
</script>

<dialog
  bind:this={dialog}
  class="m-auto max-h-[calc(100dvh-env(safe-area-inset-top)-env(safe-area-inset-bottom)-16px)] w-[min(420px,calc(100vw-24px))] overflow-y-auto overscroll-contain rounded-[14px] border border-line bg-panel p-[clamp(12px,3vw,20px)] text-fg"
>
  <div class="mb-3 flex items-center justify-between gap-4 border-b border-line pb-3">
    <h2 class="text-xl leading-tight font-semibold">Settings</h2>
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
    <button type="button" class="grid size-8 flex-none place-items-center rounded-lg border border-line bg-cell text-[22px] leading-none text-dim" aria-label="Close settings" onclick={() => dialog.close()}>&times;</button>
  </div>

  {#if tab === "general"}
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
    <p class="mt-4 border-t border-line pt-3 text-xs text-dim">
      Running {document.documentElement.dataset.app === "home" ? "as a Home Screen app" : "in the browser"}
    </p>
  {:else}
    <section class="my-3">
      <h3 class="font-semibold">Secure connection</h3>
      {#if live.https}
        <p class="mt-0.5 mb-2 text-xs text-dim">
          {secure
            ? "This page uses HTTPS, with a certificate this MPC made for itself."
            : "This page uses plain HTTP. HTTPS encrypts it, keeps the screen awake, and is needed for a password."}
        </p>
        <div class="flex flex-wrap justify-end gap-2">
          {#if !secure}<a class={button} href={`https://${location.host}/`}>Open over HTTPS</a>{/if}
          <a class={button} href="/ca.crt" download="mpc-sidekick-ca.crt">Install certificate</a>
        </div>
        <details class="mt-2 text-xs">
          <summary class="cursor-pointer text-dim">How to trust the certificate (stops the browser's warning)</summary>
          <div class="mt-2"><CertHelp /></div>
        </details>
      {:else}
        <p class="mt-0.5 text-xs text-dim">HTTPS is off on this MPC (https=0 in sidekick.conf).</p>
      {/if}
    </section>
    {#if live.https}
      <div class="border-t border-line"><PasswordSettings /></div>
    {/if}
  {/if}
</dialog>
