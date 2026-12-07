<script lang="ts">
  import { viewQLink } from "../lib/qlink";
  import type { QLink } from "../lib/types";
  import { TILES } from "./tiles/registry";

  let { q, onselect }: { q: QLink | undefined; onselect: () => void } = $props();

  let view = $derived(viewQLink(q?.n ?? "", q?.v ?? "", q?.p));
  let Tile = $derived(TILES[view.kind]);

  // Flash briefly when the name or value changes.
  let flash = $state(false);
  let lastKey: string | null = null;
  $effect(() => {
    const key = view.name + "\u0000" + view.value;
    if (lastKey !== null && key !== lastKey) {
      flash = true;
      setTimeout(() => (flash = false), 60);
    }
    lastKey = key;
  });
</script>

<button
  type="button"
  class={[
    "relative flex min-h-0 min-w-0 cursor-pointer items-center justify-center overflow-hidden rounded-lg border border-transparent p-0 text-fg [container-type:size] phone:rounded-md short:rounded-md",
    flash ? "bg-cell-hi" : "bg-cell transition-[background] duration-[350ms]",
  ]}
  onclick={onselect}
>
  <div class="relative h-[85%] w-[85%] min-w-0">
    <div class={["qlink-name absolute top-0 left-0 w-full truncate text-center", view.empty ? "text-faint" : "text-dim"]}>
      <span class="compact:hidden">{view.name}</span>
      <span class="hidden compact:inline">{view.short}</span>
    </div>
    <Tile {view} />
  </div>
</button>

