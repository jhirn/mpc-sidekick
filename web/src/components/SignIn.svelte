<script lang="ts">
  // The page's password prompt (Settings > Security sets one). Signing in keeps this browser
  // in for 30 days.
  let password = $state("");
  let error = $state("");
  let busy = $state(false);
  const secure = location.protocol === "https:";

  async function submit(e: SubmitEvent) {
    e.preventDefault();
    busy = true;
    error = "";
    try {
      const r = await fetch("/auth/login", {
        method: "POST",
        headers: { "Content-Type": "application/x-www-form-urlencoded" },
        body: new URLSearchParams({ password }).toString(),
      });
      if (r.ok) return void location.reload();
      error = ((await r.json().catch(() => ({}))) as { error?: string }).error ?? `HTTP ${r.status}`;
    } catch (err) {
      error = (err as Error).message;
    }
    busy = false;
  }
</script>

<form class="grid w-[min(360px,100%)] gap-3 rounded-[14px] border border-line bg-panel p-6" onsubmit={submit}>
  <h1 class="text-xl font-semibold">Sign in</h1>
  <p class="text-sm text-dim">This MPC's page has a password. This browser stays signed in for 30 days.</p>
  {#if secure}
    <!-- svelte-ignore a11y_autofocus -->
    <input
      class="min-h-10 rounded-lg border border-line bg-bg px-3 text-fg"
      type="password"
      autocomplete="current-password"
      placeholder="Password"
      aria-label="Password"
      bind:value={password}
      autofocus
    />
    {#if error}<p class="text-sm text-bad" role="alert">{error}</p>{/if}
    <button class="min-h-10 rounded-lg bg-accent font-semibold text-black disabled:opacity-60" disabled={busy || !password}>Sign in</button>
  {:else}
    <a class="grid min-h-10 place-items-center rounded-lg bg-accent font-semibold text-black" href={`https://${location.host}/`}
      >Open over HTTPS to sign in</a
    >
  {/if}
</form>
