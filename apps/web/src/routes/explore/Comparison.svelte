<script lang="ts">
  import { protocol } from "./protocol";
  import { SvelteURLSearchParams } from "svelte/reactivity";
  import { resolve } from "$app/paths";
  import { createQuery } from "@tanstack/svelte-query";
  import { clients } from "$lib/api/client";
  import type { Product } from "$lib/generated/edgeatlas/v1/foundation_pb";
  let {
    params,
    market,
  }: {
    params: URLSearchParams;
    market: { country: string; currency: string; bundle: string };
  } = $props();
  let ids = $derived((params.get("compare") ?? "").toLowerCase().split(","));
  let profiles = $derived((params.get("modes") ?? "").split(","));
  let valid = $derived(
    ids.length >= 2 &&
      ids.length <= 4 &&
      new Set(ids).size === ids.length &&
      ids.every((x) => /^[a-f0-9]{8}(-[a-f0-9]{4}){3}-[a-f0-9]{12}$/.test(x)),
  );
  let differences = $state(false);
  const query = createQuery(() => {
    const args = {
      ...market,
      selections: ids.map((id, i) => ({
        id,
        profileId: profiles[i] || undefined,
      })),
    };
    return {
      queryKey: ["released", "compare", args],
      queryFn: ({ signal }) => clients().comparison.compare(args, { signal }),
      enabled: valid,
      staleTime: 0,
    };
  });
  const rows: [string, (p: Product, i: number) => string][] = [
    ["Family", (p) => p.board!.family],
    ["Lifecycle", (p) => p.board!.lifecycle],
    ["AI hardware", (p) => p.board!.ai],
    ["Class", (p) => p.board!.category],
    [
      "Host",
      (p) => (p.board!.host === "true" ? "Requires host" : "Standalone"),
    ],
    ["Dependencies", (p) => p.dependencies.join(", ")],
    [
      "RAM (bytes)",
      (p) => p.memory.map((c) => c.value?.toString() ?? "Unknown").join(", "),
    ],
    ["Interfaces", (p) => p.interfaces.join(", ")],
    ["Native software", (p) => p.software.join(", ")],
    [
      "Measurements",
      (p, i) =>
        p.modes
          .find((m) => m.id === query.data?.profiles[i])
          ?.readings.map((r) =>
            [
              r.value || r.state,
              r.unit,
              r.scope,
              r.statistic,
              r.basis,
              r.precision,
              r.sparsity,
              r.method,
              protocol(r.workload),
            ].join(" "),
          )
          .join("\n") ?? "",
    ],
    [
      "Price",
      (p) =>
        p.price
          ? p.price.currency +
            " " +
            p.price.amount +
            " · " +
            p.board!.observed.slice(0, 10)
          : "",
    ],
  ];
  function modeURL(index: number, id: string) {
    const next = new SvelteURLSearchParams(params);
    const chosen = [...(query.data?.profiles ?? [])];
    chosen[index] = id;
    next.set("modes", chosen.join(","));
    return `/explore?${next}` as const;
  }
</script>

<h1>Compare hardware</h1>
{#if !valid}<p role="alert">Choose 2–4 distinct published variants.</p>
{:else if query.isError || query.isPaused}<p role="alert">
    Cannot compare these published variants. Check your connection and
    selections.
  </p>
  <button onclick={() => query.refetch()}>Retry</button>
{:else if query.data}
  {const data = $derived(query.data)}
  {#if data.products.some((p) => p.board?.host === "true" || p.board?.category !== data.products[0].board?.category)}
    <strong>
      Check host dependencies before comparing costs. An accelerator or module
      may need additional hardware.
    </strong>
  {/if}
  <div class="actions">
    <label>
      <input type="checkbox" bind:checked={differences} /> Differences only
    </label>
    <button onclick={() => query.refetch()}>
      {query.isFetching ? "Refreshing…" : "Refresh"}
    </button>
    <a href={resolve(`/explore?${params}`)}>Shareable link</a>
  </div>
  <p>
    {market.country} · {market.currency} · {market.bundle} only. Extras may cost more.
  </p>
  <!-- svelte-ignore a11y_no_noninteractive_tabindex (keyboard scrolling for wide comparison) -->
  <div class="scroll" role="region" aria-label="Comparison table" tabindex="0">
    <table>
      <caption>Specifications by operating mode</caption>
      <thead>
        <tr>
          <th scope="col">Product</th>{#each data.products as p (p.id)}<th
              scope="col"
            >
              <a
                href={resolve(
                  `/explore?id=${p.id}&${new SvelteURLSearchParams(market)}`,
                )}
              >
                {p.model}
              </a>
              <p>{p.board?.maker} {p.board?.part}</p>
            </th>{/each}
        </tr>
      </thead>
      <tbody>
        <tr>
          <th scope="row">Mode</th>{#each data.products as p, i (p.id)}<td>
              {#each p.modes as mode (mode.id)}<a
                  href={resolve(modeURL(i, mode.id))}
                  aria-current={mode.id === data.profiles[i]
                    ? "true"
                    : undefined}
                >
                  {mode.name}
                  {mode.firmware}
                  {mode.id === data.profiles[i] ? "(selected)" : ""}
                </a>{/each}
            </td>{/each}
        </tr>
        {#each rows as row (row[0])}
          {const values = $derived(data.products.map(row[1]))}
          {#if !differences || new Set(values).size > 1}
            <tr>
              <th scope="row">{row[0]}</th>{#each values as v, i (i)}<td>
                  {v || "Unknown"}
                </td>{/each}
            </tr>
          {/if}
        {/each}
        {#each [data.efficiencies, data.costs] as values, i (i)}
          {#if values.length && (!differences || new Set(values).size > 1)}
            <tr>
              <th scope="row">
                {i === 0 ? "FPS/W" : market.currency + " per FPS"}
              </th>
              {#each values as value, j (j)}<td>
                  {value}
                  <div
                    aria-hidden="true"
                    class="bar"
                    style:width={(Number(value) /
                      Math.max(0.0001, ...values.map(Number))) *
                      100 +
                      "%"}
                  ></div>
                </td>{/each}
            </tr>
          {/if}
        {/each}
        <tr>
          <th scope="row">Reference</th>{#each data.products as p (p.id)}<td>
              <a href={p.board?.url} target="_blank" rel="external noreferrer">
                {p.board?.title} · {p.board?.retrieved.slice(0, 10)}
              </a>
              {#if p.board?.offerUrl}<a
                  href={p.board.offerUrl}
                  target="_blank"
                  rel="external noreferrer"
                >
                  {p.board.seller} listing
                </a>{/if}
              <small>Revision {p.revisionId}</small>
            </td>{/each}
        </tr>
      </tbody>
    </table>
  </div>
  {#if data.omission}<p>FPS/W omitted. {data.omission}</p>{/if}
  {#if data.costOmission}<p>Cost per FPS omitted. {data.costOmission}</p>{/if}
  <small>Release {data.releaseId}</small>
{:else}<p>Loading comparison…</p>{/if}

<style>
  .scroll {
    overflow-x: auto;
    margin: 1.5rem 0;
  }
  th,
  td {
    min-width: 12rem;
    vertical-align: top;
    padding: 1rem;
    white-space: normal;
    border-bottom: 1px solid var(--line);
  }
  td {
    white-space: pre-line;
    scroll-margin-left: 8rem;
  }
  th a,
  td a {
    scroll-margin-left: 8rem;
  }
  th:first-child {
    position: sticky;
    left: 0;
    min-width: 8rem;
    padding: 0.85rem 0.55rem;
    background: var(--soft);
  }
  small,
  td a {
    display: block;
    margin: 0.55rem 0;
  }
  .bar {
    height: 0.6rem;
    background: var(--ink);
    margin: 0.5rem 0;
  }
</style>
