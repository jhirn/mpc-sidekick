<script lang="ts">
  // Settings > Security > Password: set, change, remove, sign out. Only over HTTPS, so the
  // password never crosses the network in the clear.
  import { onMount } from "svelte";

  const secure = location.protocol === "https:";
  let isSet = $state<boolean | null>(null);
  let current = $state("");
  let next = $state("");
  let again = $state("");
  let message = $state("");
  let error = $state("");
  let busy = $state(false);

  async function refresh() {
    try {
      isSet = ((await (await fetch("/auth", { cache: "no-store" })).json()) as { set: boolean }).set;
    } catch {
      isSet = null;
    }
  }
  onMount(refresh);

  async function post(path: string, body: Record<string, string>) {
    const r = await fetch(path, {
      method: "POST",
      headers: { "Content-Type": "application/x-www-form-urlencoded" },
      body: new URLSearchParams(body).toString(),
    });
    if (!r.ok) throw new Error(((await r.json().catch(() => ({}))) as { error?: string }).error ?? `HTTP ${r.status}`);
  }

  async function save(remove: boolean) {
    error = message = "";
    if (!remove && next !== again) return void (error = "The new passwords don't match.");
    busy = true;
    try {
      await post("/auth/password", { current, new: remove ? "" : next });
      message = remove
        ? "Password removed: anyone on your network can use the page."
        : isSet
          ? "Password changed. Other browsers need to sign in again."
          : "Password set. This browser stays signed in; others need to sign in.";
      current = next = again = "";
      await refresh();
    } catch (e) {
      error = (e as Error).message;
    }
    busy = false;
  }

  async function signOut() {
    await post("/auth/logout", {}).catch(() => {});
    location.reload();
  }

  const input = "min-h-10 w-full rounded-lg border border-line bg-bg px-3 text-fg";
</script>

<section class="my-3">
  <h3 class="font-semibold">Password</h3>
  <p class="mt-0.5 mb-2 text-xs text-dim">
    {#if isSet === null}
      …
    {:else if isSet}
      On: browsers need it to use the page, and stay signed in for 30 days.
    {:else}
      Off: anyone on your network can use the page.
    {/if}
    Forgot it? Over SSH: <code class="text-fg">sh /data/mpc-addins/sidekick/relay.sh password reset</code>
  </p>
  {#if !secure}
    <p class="text-xs text-warn">Open the page over HTTPS to set a password, so it isn't sent in the clear.</p>
  {:else if isSet !== null}
    <form
      class="grid gap-2"
      onsubmit={(e) => {
        e.preventDefault();
        void save(false);
      }}
    >
      {#if isSet}<input class={input} type="password" autocomplete="current-password" placeholder="Current password" aria-label="Current password" bind:value={current} />{/if}
      <input class={input} type="password" autocomplete="new-password" placeholder={isSet ? "New password" : "Password"} aria-label="New password" bind:value={next} />
      <input class={input} type="password" autocomplete="new-password" placeholder="Again" aria-label="New password again" bind:value={again} />
      {#if error}<p class="text-xs text-bad" role="alert">{error}</p>{/if}
      {#if message}<p class="text-xs text-ok" role="status">{message}</p>{/if}
      <div class="flex flex-wrap justify-end gap-2">
        {#if isSet}
          <button type="button" class="rounded-lg border border-line px-3 py-1.5 text-[13px]" onclick={signOut}>Sign out</button>
          <button type="button" class="rounded-lg border border-line px-3 py-1.5 text-[13px] disabled:opacity-50" disabled={busy || !current} onclick={() => save(true)}>Remove</button>
        {/if}
        <button class="rounded-lg bg-accent px-3 py-1.5 text-[13px] font-semibold text-black disabled:opacity-50" disabled={busy || !next || (isSet && !current)}
          >{isSet ? "Change" : "Set password"}</button
        >
      </div>
    </form>
  {/if}
</section>
