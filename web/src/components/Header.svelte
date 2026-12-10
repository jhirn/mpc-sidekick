<script lang="ts">
  import { live } from "../lib/live.svelte";
  import { settings, type Tab } from "../lib/settings.svelte";

  let { onsettings, onstatus }: { onsettings: () => void; onstatus: () => void } = $props();
  const TABS: [Tab, string][] = [["qlinks", "Q-Links"], ["controls", "Controls"]];
  const DOT = { "": "bg-faint", ok: "bg-ok", warn: "bg-warn", bad: "bg-bad" } as const;
  let label = $derived(live.message ? `${live.status}: ${live.message}` : live.status);
  let track = $derived(live.mpc?.track ?? {});
</script>

<header
  class={[
    "flex items-center gap-2.5 border-b border-line bg-panel px-3.5 py-2 phone:border-0 phone:bg-bg phone:px-2 phone:py-1 short:border-0 short:bg-bg short:px-1.5 short:py-0.5",
    !live.connected && "justify-end",
  ]}
>
  <button type="button" class="grid size-[30px] flex-none place-items-center rounded-full focus-visible:outline-2 focus-visible:outline-accent" title={live.message || live.status} aria-label={label} onclick={onstatus}>
    <span class={["grid size-[18px] place-items-center rounded-full text-xs font-extrabold text-bg", DOT[live.dot]]}>
      {live.dot === "warn" || live.dot === "bad" ? "!" : ""}
    </span>
  </button>
  {#if live.connected}
    <div class="min-w-0 phone:hidden short:hidden">
      <div class="text-xs tracking-[.12em] text-accent uppercase">{live.mpc?.mode || "—"}</div>
      <div class="truncate text-[17px] font-semibold">
        {track.name || "—"}
        {#if track.count}<small class="ml-1.5 font-normal text-dim">{(track.index ?? 0) + 1} / {track.count}</small>{/if}
      </div>
    </div>
    <span class="flex-1"></span>
    <nav class="flex rounded-lg border border-line p-0.5" aria-label="Pages">
      {#each TABS as [id, name] (id)}
        <button
          type="button"
          class={["rounded-md px-3 py-1 text-[13px] font-semibold short:py-0.5 short:text-xs", settings.tab === id ? "bg-accent text-black" : "text-dim"]}
          aria-current={settings.tab === id ? "page" : undefined}
          onclick={() => settings.setTab(id)}>{name}</button
        >
      {/each}
    </nav>
    <span class="flex-1 phone:hidden short:hidden"></span>
    <span class="text-xs whitespace-nowrap text-dim phone:hidden short:hidden">
      {live.status}
      {#if live.relayCpu !== null}
        <span class="ml-1.5 text-faint" title="The relay's CPU use, in percent of one core, over the last 5 seconds"
          >· relay {live.relayCpu.toFixed(1)}% CPU</span
        >
      {/if}
    </span>
  {/if}
  <button type="button" class="rounded-lg border border-line px-2.5 py-1.5 text-[13px] text-dim phone:px-2 phone:py-1 phone:text-xs short:px-2 short:py-[3px] short:text-[11px]" onclick={onsettings}>Settings</button>
</header>
