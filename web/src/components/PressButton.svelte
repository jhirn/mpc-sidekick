<script lang="ts">
  import type { Snippet } from "svelte";
  // A big touch button that shows pressed while the finger is down.
  let { onclick, title, disabled = false, children }: { onclick: () => void; title?: string; disabled?: boolean; children: Snippet } = $props();
  let pressed = $state(false);
</script>

<button
  type="button"
  class={["tile-btn", pressed && "pressed"]}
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
