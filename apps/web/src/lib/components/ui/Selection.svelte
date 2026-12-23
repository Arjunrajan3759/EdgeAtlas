<script lang="ts">
  import Plus from "@lucide/svelte/icons/plus";
  import Check from "@lucide/svelte/icons/check";
  import { useTray } from "$lib/stores/tray.svelte";
  let { index }: { index: number } = $props();
  const tray = useTray();
  let selected = $derived(tray.selected.includes(index));
</script>

<button aria-pressed={selected} onclick={() => tray.toggle(index)}>
  {#if selected}<Check size={17} />Selected{:else}<Plus size={17} />Compare{/if}
</button>
