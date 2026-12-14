<script lang="ts">
  // Pairing: the MPC shows a 6-digit code on its own screen; entering it here pairs this
  // browser for good (until it's unpaired).
  let step = $state<"ask" | "code">("ask");
  let code = $state("");
  let error = $state("");
  let busy = $state(false);

  // A name for this device in the MPC's list of paired devices.
  const label = (() => {
    const ua = navigator.userAgent;
    if (/iPad/.test(ua) || (/Macintosh/.test(ua) && navigator.maxTouchPoints > 1)) return "iPad";
    if (/iPhone/.test(ua)) return "iPhone";
    if (/Android/.test(ua)) return "Android";
    if (/Macintosh/.test(ua)) return "Mac";
    if (/Windows/.test(ua)) return "Windows";
    return "Browser";
  })();

  async function post(path: string, body: Record<string, string> = {}) {
    const r = await fetch(path, {
      method: "POST",
      headers: { "Content-Type": "application/x-www-form-urlencoded" },
      body: new URLSearchParams(body).toString(),
    });
    if (!r.ok) {
      const e = new Error(((await r.json().catch(() => ({}))) as { error?: string }).error ?? `HTTP ${r.status}`);
      (e as Error & { status: number }).status = r.status;
      throw e;
    }
  }

  async function ask() {
    busy = true;
    error = "";
    try {
      await post("/pair/start");
      step = "code";
      code = "";
    } catch (e) {
      error = (e as Error).message;
    }
    busy = false;
  }

  async function finish(e: SubmitEvent) {
    e.preventDefault();
    busy = true;
    error = "";
    try {
      await post("/pair/finish", { code, label });
      location.reload();
      return;
    } catch (err) {
      error = (err as Error).message;
      if ((err as Error & { status?: number }).status === 410) step = "ask";
    }
    busy = false;
  }
</script>

<section class="grid w-[min(380px,100%)] min-w-0 gap-3 rounded-[14px] border border-line bg-panel p-6">
  <h1 class="text-xl font-semibold">Pair this device</h1>
  {#if step === "ask"}
    <p class="text-sm text-dim">
      Like plugging in a controller: Sidekick shows a code on the MPC's screen, and you enter it here. This device then
      stays paired.
    </p>
    {#if error}<p class="text-sm text-bad" role="alert">{error}</p>{/if}
    <button type="button" class="min-h-10 rounded-lg bg-accent font-semibold text-black disabled:opacity-60" disabled={busy} onclick={ask}
      >Show a code on the MPC</button
    >
  {:else}
    <p class="text-sm text-dim">Enter the 6-digit code on the MPC's screen.</p>
    <form class="grid min-w-0 gap-3" onsubmit={finish}>
      <!-- Not a login: autocomplete off and the password managers' opt-outs (1Password,
           LastPass, Dashlane), so none of them offers to fill or save it. -->
      <!-- svelte-ignore a11y_autofocus -->
      <input
        class="min-h-12 w-full min-w-0 rounded-lg border border-line bg-bg px-3 text-center text-2xl tracking-[.3em] text-fg tabular-nums"
        type="text"
        name="sidekick-pairing"
        inputmode="numeric"
        pattern="[0-9]*"
        autocomplete="off"
        autocorrect="off"
        spellcheck="false"
        data-1p-ignore
        data-lpignore="true"
        data-form-type="other"
        size="6"
        maxlength="6"
        placeholder="000000"
        aria-label="Pairing code"
        bind:value={code}
        autofocus
      />
      {#if error}<p class="text-sm text-bad" role="alert">{error}</p>{/if}
      <button class="min-h-10 rounded-lg bg-accent font-semibold text-black disabled:opacity-60" disabled={busy || code.trim().length !== 6}>Pair</button>
      <button type="button" class="text-sm text-dim underline" disabled={busy} onclick={ask}>Show a new code</button>
    </form>
  {/if}
</section>
