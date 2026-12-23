<script lang="ts">
  let {
    title,
    unit,
    rows,
  }: {
    title: string;
    unit: string;
    rows: { label: string; value?: bigint }[];
  } = $props();
  let max = $derived(
    rows.reduce(
      (n, r) => (r.value !== undefined && r.value > n ? r.value : n),
      1n,
    ),
  );
</script>

<table>
  <caption>{title} ({unit})</caption>
  <thead>
    <tr>
      <th scope="col">Source</th><th scope="col">Capacity ({unit})</th><th
        class="bars"
        aria-hidden="true"
      ></th>
    </tr>
  </thead>
  <tbody>
    {#each rows as row (row.label)}
      <tr>
        <th scope="row">{row.label}</th><td>
          {row.value?.toLocaleString("en-US") ?? "Unavailable"}
        </td>
        <td class="bars" aria-hidden="true">
          {#if row.value !== undefined}<div
              class="bar"
              style:width={Number((row.value * 10000n) / max) / 100 + "%"}
            ></div>{/if}
        </td>
      </tr>
    {/each}
  </tbody>
</table>
