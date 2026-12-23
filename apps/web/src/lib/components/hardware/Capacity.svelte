<script lang="ts">
  import { useVariant } from "$lib/queries/variants";
  import BarTable from "$lib/components/ui/BarTable.svelte";
  let { id }: { id: string } = $props();
  const query = useVariant(() => id);
  let memory = $derived(query.data?.product?.memory ?? []);
</script>

{#if memory.length}
  <BarTable
    title="Memory capacity"
    unit="bytes"
    rows={memory.map((entry, i) => ({
      label: "Pool " + (i + 1),
      value: entry.value,
    }))}
  />
{:else if query.data?.product}<p>
    Memory data unavailable for this sample.
  </p>{/if}
