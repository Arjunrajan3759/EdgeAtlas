<script lang="ts">
  import { resolve } from "$app/paths";
  import { page } from "$app/state";
  import { useQueryClient } from "@tanstack/svelte-query";
  import { Code, ConnectError } from "@connectrpc/connect";
  import ArrowLeft from "@lucide/svelte/icons/arrow-left";
  import RefreshCw from "@lucide/svelte/icons/refresh-cw";
  import { classes, detail } from "$lib/hardware";
  import { useVariant, refreshVariant } from "$lib/queries/variants";
  import Capacity from "$lib/components/hardware/Capacity.svelte";
  import Selection from "$lib/components/ui/Selection.svelte";
  import Notice from "$lib/components/ui/Notice.svelte";
  const client = useQueryClient();
  let index = $derived(
    classes.findIndex((item) => item.id === page.url.searchParams.get("id")),
  );
  let id = $derived(classes[index]?.id ?? "");
  const query = useVariant(() => id);
  let product = $derived(query.data?.product);
  let denied = $derived(
    query.error instanceof ConnectError &&
      [Code.PermissionDenied, Code.Unauthenticated].includes(query.error.code),
  );
  let unavailable = $derived(
    query.error instanceof ConnectError && query.error.code === Code.NotFound,
  );
  const retry = () => {
    void refreshVariant(client, id);
  };
</script>

<svelte:head><title>Sample detail | EdgeAtlas</title></svelte:head>
<section class="page">
  <a class="back" href={resolve("/explore")}><ArrowLeft size={16} />Explore</a>
  <p class="eyebrow">Synthetic sample</p>
  <h1>{denied || !product ? "Board detail" : product.model}</h1>
  <div class="actions">
    {#each classes as item, i (item.id)}<a
        class="button"
        aria-current={i === index ? "page" : undefined}
        href={resolve(detail(i))}
      >
        Model {i + 1}
      </a>{/each}
  </div>
  {#if !id || unavailable}
    <Notice
      message="Sample not found. Return to Explore or load the test fixtures."
    />
  {:else if denied}
    <Notice
      message="Access denied. Return to Explore to choose a public sample."
    />
  {:else}
    {#if query.fetchStatus === "paused" || !navigator.onLine}
      <Notice
        message="You are offline. Reconnect to update this sample."
        {retry}
      />
    {:else if query.isError}
      <Notice message="Could not load the latest sample." {retry} />
    {:else if query.isFetching}
      <p role="status">
        {product ? "Refreshing sample..." : "Loading sample..."}
      </p>
      {#if !product}<div class="skeleton" aria-hidden="true"></div>{/if}
    {:else if !product}
      <Notice message="No sample data returned." {retry} />
    {/if}
    <div class={{ hidden: !product }}>
      <div class="row item">
        <div>
          <h2>{classes[index].name}</h2>
          {#if product?.price}
            <p>
              {product.price.currency}
              {product.price.amount} &middot; Observed {product.price.observedAt
                ? new Date(Number(product.price.observedAt.seconds) * 1000)
                    .toISOString()
                    .slice(0, 10)
                : "date unavailable"}
            </p>
          {:else}<p>Price unavailable</p>{/if}
        </div>
        <div class="actions">
          <button aria-label="Refresh sample" class="icon" onclick={retry}>
            <RefreshCw size={17} />
          </button><Selection {index} />
        </div>
      </div>
      <Capacity {id} />
    </div>
  {/if}
</section>
