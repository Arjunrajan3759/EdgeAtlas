<script lang="ts">
  import { resolve } from "$app/paths";
  import { createQuery } from "@tanstack/svelte-query";
  import { clients } from "$lib/api/client";
  let page = $state(1);
  const catalogue = createQuery(() => ({
    queryKey: ["released", page],
    queryFn: ({ signal }) => clients().admin.released({ page }, { signal }),
    staleTime: 0,
    retry: false,
  }));
</script>

<svelte:head><title>Published catalogue | EdgeAtlas</title></svelte:head>
<section class="page">
  <p class="eyebrow">Evidence library</p>
  <h1>Published catalogue</h1>
  <p class="intro">
    Manufacturer ratings describe advertised peaks. Precision and power modes
    can differ. Prices exclude unknown extras.
  </p>
  {#if catalogue.isError}<button onclick={() => catalogue.refetch()}>
      Retry catalogue
    </button>
  {:else if catalogue.data}
    <p>{catalogue.data.total} variants - India / INR - Board only</p>
    <div class="grid">
      {#each catalogue.data.items as item (item.id)}
        {#each item.board ? [item.board] : [] as b (b.model)}
          <article>
            <p class="eyebrow">{b.maker} / {b.category}</p>
            <h2><a href={resolve(`/explore?id=${item.id}`)}>{b.model}</a></h2>
            <p>{b.ai} - {b.profile}</p>
            {#if item.metricState === "disputed"}<strong>
                Disputed AI peak
              </strong>
            {:else if b.value}<strong>
                {b.value}
                {b.unit} - {b.scope}
              </strong>{/if}
            <p>
              {b.host === "true"
                ? "Requires host"
                : "No external compute host"}{b.compatibility
                ? " - " + b.compatibility
                : ""}
            </p>
            <p>Lifecycle - {b.lifecycle}</p>
            {#if b.amount}<p>
                <a
                  href={b.offerUrl}
                  rel="external noreferrer noopener"
                  target="_blank"
                >
                  {b.currency}
                  {b.amount}
                </a>
                - {b.observed.slice(0, 10)}
                {item.stale ? " - Stale" : ""}
                {item.eligibleOffer ? "" : " - Ineligible"}
              </p>{:else}<p>Price unknown</p>{/if}
            <details>
              <summary>View evidence</summary>
              <p>{b.family} {b.part}</p>
              <a
                href={b.url}
                rel="external noreferrer noopener"
                target="_blank"
              >
                {b.title} - {b.section}
              </a>
              <p>{b.retrieved}</p>
              {#if b.lifecycleUrl}<p>
                  <a
                    href={b.lifecycleUrl}
                    rel="external noreferrer noopener"
                    target="_blank"
                  >
                    Lifecycle
                  </a>
                  - {b.lifecycleDate}
                </p>{/if}
              {#if b.compatibilityUrl}<p>
                  <a
                    href={b.compatibilityUrl}
                    rel="external noreferrer noopener"
                    target="_blank"
                  >
                    Host requirements
                  </a>
                  - {b.compatibilityDate}
                </p>{/if}
            </details>
          </article>
        {/each}
      {/each}
    </div>
    {#if page > 1}<button onclick={() => page--}>Previous</button>{/if}
    {#if catalogue.data.total > page * 50}<button onclick={() => page++}>
        Next
      </button>{/if}
  {:else}<p>Loading catalogue...</p>{/if}
  <a href={resolve("/explore")}>Back to Explore</a>
</section>

<style>
  .grid {
    display: grid;
    grid-template-columns: repeat(auto-fit, minmax(min(100%, 320px), 1fr));
    gap: 1rem;
    margin: 1.5rem 0;
  }
  article {
    border: 1px solid var(--line);
    padding: 1.4rem;
    border-radius: 1rem;
    overflow-wrap: anywhere;
  }
  p {
    color: var(--sub);
    margin: 0.5rem 0;
  }
  h2 {
    font-size: 1.35rem;
    font-weight: 700;
  }
  summary,
  button {
    cursor: pointer;
    font-weight: bold;
  }
  a,
  button {
    text-decoration: underline;
  }
</style>
