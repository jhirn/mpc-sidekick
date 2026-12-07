<script lang="ts">
  import type { CellView } from "../../lib/qlink";
  let { view }: { view: CellView } = $props();
</script>

<div class="absolute inset-x-0 top-1/2 z-10 flex -translate-y-1/2 items-center justify-center gap-1.5">
  <span class={["qlink-value", view.empty && "text-faint"]}>{view.value}</span>
</div>
