<script lang="ts">
  import type { Snippet } from "svelte";
  // A big touch button that shows pressed while the finger is down.
  // `pressed`: stays lit (a toggle that's on).
  let {
    onclick,
    title,
    disabled = false,
    pressed: on = false,
    children,
  }: { onclick: () => void; title?: string; disabled?: boolean; pressed?: boolean; children: Snippet } = $props();
  let pressed = $state(false);
</script>

<button
  type="button"
  class={["tile-btn", (pressed || on) && "pressed"]}
  aria-pressed={on || undefined}
  {title}
  {disabled}
  onpointerdown={() => (pressed = true)}
  onpointerup={() => (pressed = false)}
  onpointerleave={() => (pressed = false)}
  onpointercancel={() => (pressed = false)}
  {onclick}
>
  {@render children()}
</button>
