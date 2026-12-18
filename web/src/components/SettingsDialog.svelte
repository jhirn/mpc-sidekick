<script lang="ts">
  import { onMount } from "svelte";
  import { post } from "../lib/api";
  import { settings, type Arrange, type MomentaryShow, type Theme } from "../lib/settings.svelte";

  let tab = $state<"general" | "security">("general");
  const TABS = [
    ["general", "General"],
    ["security", "Security"],
  ] as const;

  // Pairing: Never (default), Once per device, Every reboot (relay/pairing.go).
  type PairMode = "never" | "device" | "reboot";
  let pairMode = $state<PairMode>("never");
  let paired = $state(false);
  let pairError = $state("");
  const MODES: [PairMode, string][] = [
    ["never", "Never"],
    ["device", "Once per device"],
    ["reboot", "Every reboot"],
  ];
  // HTTPS only (relay/security.go): Sidekick answers only through MPC Gateway. It can only be
  // turned on from a page that came through the gateway, so the gateway is known to work.
  const GATEWAY_DOCS = "https://github.com/jhirn/mpc-sidekick/blob/main/docs/mpc-gateway.md";
  const HTTPS_OFF = "sh /data/mpc-addins/sidekick/relay.sh https-off";
  let httpsOnly = $state(false);
  let viaGateway = $state(false);
  let gatewayInstalled = $state(false);
  let httpsError = $state("");
  onMount(async () => {
    try {
      const r = await fetch("pair", { cache: "no-store" });
      if (r.ok) {
        const p = (await r.json()) as { mode: PairMode; paired: boolean };
        pairMode = p.mode;
        paired = p.paired;
      }
    } catch {}
    try {
      const r = await fetch("security", { cache: "no-store" });
      if (r.ok) ({ httpsOnly, viaGateway, gatewayInstalled } = (await r.json()) as { httpsOnly: boolean; viaGateway: boolean; gatewayInstalled: boolean });
    } catch {}
  });
  async function setHttpsOnly(e: Event & { currentTarget: HTMLInputElement }) {
    const on = e.currentTarget.checked;
    if (
      on &&
      !confirm(
        "Turn on HTTPS only?\n\nSidekick will only open through MPC Gateway. If the gateway stops working or you forget its password, Sidekick can't be reached until you run this over SSH:\n\n" +
          HTTPS_OFF +
          "\n\nor uninstall and reinstall Sidekick.",
      )
    ) {
      e.currentTarget.checked = false;
      return;
    }
    httpsError = "";
    const r = await post("security/https-only", { on: on ? "1" : "0" }).catch(() => null);
    if (!r?.ok) {
      httpsError = r ? (((await r.json().catch(() => ({}))) as { error?: string }).error ?? `HTTP ${r.status}`) : "The MPC didn't answer.";
      e.currentTarget.checked = httpsOnly;
      return;
    }
    httpsOnly = on;
  }
  async function setPairMode(e: Event & { currentTarget: HTMLSelectElement }) {
    const next = e.currentTarget.value as PairMode;
    if (pairMode === "device" && next === "reboot" && !confirm("Every device, this one included, is unpaired now and needs a new code from the MPC. Switch?")) {
      e.currentTarget.value = pairMode;
      return;
    }
    pairError = "";
    const r = await post("pair/mode", { mode: next, label: deviceLabel() }).catch(() => null);
    if (!r?.ok) {
      pairError = r ? (((await r.json().catch(() => ({}))) as { error?: string }).error ?? `HTTP ${r.status}`) : "The MPC didn't answer.";
      e.currentTarget.value = pairMode;
      return;
    }
    if (next === "reboot" && pairMode === "device") return void location.reload(); // unpaired: pair again
    paired = next !== "never";
    pairMode = next;
  }
  // A name for this device in the MPC's list of paired devices.
  function deviceLabel() {
    const ua = navigator.userAgent;
    if (/iPad/.test(ua) || (/Macintosh/.test(ua) && navigator.maxTouchPoints > 1)) return "iPad";
    if (/iPhone/.test(ua)) return "iPhone";
    if (/Android/.test(ua)) return "Android";
    if (/Macintosh/.test(ua)) return "Mac";
    if (/Windows/.test(ua)) return "Windows";
    return "Browser";
  }
  async function unpair() {
    await post("pair/forget").catch(() => {});
    location.reload();
  }

  let dialog: HTMLDialogElement;
  export function open(which?: "general" | "security") {
    if (which) tab = which;
    dialog.showModal();
  }
  const row = "my-2.5 grid min-h-10 grid-cols-[minmax(0,1fr)_minmax(130px,1fr)] items-center gap-3 phone:grid-cols-1 phone:gap-1.5";
  const select = "min-h-10 w-full min-w-0 rounded-lg border border-line bg-bg px-2 py-1.5 text-fg";
</script>

<!-- A dialog: modal, over a backdrop. Closes with ×, Escape, or a click on the backdrop (outside its box). -->
<dialog
  bind:this={dialog}
  onclick={(e) => {
    const r = dialog.getBoundingClientRect();
    if (e.target === dialog && (e.clientX < r.left || e.clientX > r.right || e.clientY < r.top || e.clientY > r.bottom)) dialog.close();
  }}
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
      <span>Show Momentary<small class="block text-xs text-dim">The Q-Link's Momentary button next to LEARN (MPC OS 3.11)</small></span>
      <select class={select} value={settings.momentary} onchange={(e) => settings.setMomentary(e.currentTarget.value as MomentaryShow)}>
        <option value="always">Always</option>
        <option value="learn">While learning</option>
      </select>
    </label>
    <label class={row}>
      <span>Show overhead<small class="block text-xs text-dim">Sidekick's CPU use on the MPC, with the last minute graphed</small></span>
      <input type="checkbox" class="size-5 justify-self-end accent-accent" checked={settings.showOverhead} onchange={(e) => settings.setShowOverhead(e.currentTarget.checked)} />
    </label>
  {:else}
    <label class={row}>
      <span
        >Pairing<small class="block text-xs text-dim">A new device enters a code shown on the MPC's screen before it can connect.</small></span
      >
      <select class={select} value={pairMode} onchange={setPairMode}>
        {#each MODES as [id, name] (id)}<option value={id}>{name}</option>{/each}
      </select>
    </label>
    {#if pairError}<p class="text-xs text-bad" role="alert">{pairError}</p>{/if}
    <p class="text-xs text-dim">
      <b class="font-semibold text-fg">Once per device</b>: a device stays paired until you unpair it.
      <b class="font-semibold text-fg">Every reboot</b>: each MPC reboot unpairs every device.
    </p>
    {#if paired && pairMode !== "never"}
      <div class={row}>
        <span>This device is paired<small class="block text-xs text-dim">Unpairing it asks for a new code from the MPC.</small></span>
        <button type="button" class="justify-self-end rounded-lg border border-line px-3 py-1.5 text-[13px]" onclick={unpair}>Unpair</button>
      </div>
    {/if}
    <h3 class="mt-4 border-t border-line pt-3 text-[15px] font-semibold">HTTPS</h3>
    <label class={row}>
      <span
        >HTTPS only<small class="block text-xs text-dim"
          >Only open through <a class="text-accent underline" href={GATEWAY_DOCS} target="_blank" rel="noopener">MPC Gateway</a>
          (encrypted, behind its password). Plain http://…:6740 is sent to the gateway.</small
        ></span
      >
      <input
        type="checkbox"
        class="size-5 justify-self-end accent-accent disabled:opacity-40"
        checked={httpsOnly}
        disabled={!httpsOnly && !viaGateway}
        onchange={setHttpsOnly}
      />
    </label>
    {#if httpsError}<p class="text-xs text-bad" role="alert">{httpsError}</p>{/if}
    {#if !httpsOnly && !viaGateway}
      <p class="text-xs text-dim">
        {gatewayInstalled ? "MPC Gateway is installed: open Sidekick through it" : "Set up MPC Gateway, then open Sidekick through it"}
        (https://&lt;MPC&gt;/sidekick/) to turn this on.
        <a class="text-accent underline" href={GATEWAY_DOCS} target="_blank" rel="noopener">How to set up MPC Gateway</a>
      </p>
    {/if}
    <p class="mt-2 rounded-lg border border-bad/60 bg-bg p-2.5 text-xs text-dim" role="note">
      <b class="font-semibold text-bad">Warning:</b> with HTTPS only on, Sidekick can't be reached if MPC Gateway stops
      working or you forget its password. Getting it back then takes SSH (<code class="text-fg">{HTTPS_OFF}</code>) or
      uninstalling and reinstalling Sidekick.
    </p>
  {/if}
</dialog>
