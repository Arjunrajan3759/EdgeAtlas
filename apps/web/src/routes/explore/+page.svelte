<script lang="ts">
  import { protocol } from "./protocol";
  import { SvelteURLSearchParams } from "svelte/reactivity";
  import { resolve } from "$app/paths";
  import { goto } from "$app/navigation";
  import { page } from "$app/state";
  import { createQuery } from "@tanstack/svelte-query";
  import { clients } from "$lib/api/client";
  import { useTray } from "$lib/stores/tray.svelte";
  import { classes } from "$lib/hardware";
  import type { Product } from "$lib/generated/edgeatlas/v1/foundation_pb";
  import Comparison from "./Comparison.svelte";
  const tray = useTray();
  let params = $derived(page.url.searchParams);
  const uuid = /^[0-9a-f]{8}(-[0-9a-f]{4}){3}-[0-9a-f]{12}$/i;
  function get(key: string) {
    return params.get(key)?.trim() ?? "";
  }
  function list(key: string) {
    return [
      ...new Set(
        get(key)
          .split(",")
          .map((x) => x.trim())
          .filter(Boolean),
      ),
    ];
  }
  function numeric(key: string) {
    return /^\d{1,15}(\.\d{1,4})?$/.test(get(key)) ? get(key) : "";
  }
  let current = $derived(
    /^[1-9]\d{0,5}$/.test(get("page")) ? Number(get("page")) : 1,
  );
  let id = $derived(get("id"));
  let directory = $derived(params.has("directory"));
  let comparing = $derived(params.has("compare"));
  let market = $derived({
    country: /^[A-Z]{2}$/.test(get("country")) ? get("country") : "IN",
    currency: /^[A-Z]{3}$/.test(get("currency")) ? get("currency") : "INR",
    bundle: get("bundle") || "board",
  });
  let request = $derived({
    ...market,
    query: get("q").slice(0, 200),
    makers: list("maker"),
    classes: list("class").filter((x) => classes.some((c) => c.slug === x)),
    interfaces: list("interfaces"),
    software: list("software"),
    standalone: get("host") === "yes",
    minimumBytes: /^\d{1,8}$/.test(get("ram"))
      ? BigInt(get("ram")) * 1073741824n
      : undefined,
    budget: numeric("budget"),
    maximumWatts: numeric("power"),
    minimumFps: numeric("fps"),
    sort: ["price", "performance"].includes(get("sort")) ? get("sort") : "name",
    page: { number: current },
  });
  const results = createQuery(() => {
    const args = id
      ? { ...market, variantId: id }
      : directory
        ? { page: { size: 1 } }
        : request;
    return {
      queryKey: [
        "released",
        "search",
        JSON.stringify(args, (_, v) => (typeof v === "bigint" ? String(v) : v)),
      ],
      queryFn: ({ signal }) =>
        clients().catalogue.listVariants(args, { signal }),
      enabled: !comparing && (!id || uuid.test(id)),
      staleTime: 0,
    };
  });
  function change(key: string, value: string) {
    const next = new SvelteURLSearchParams(params);
    next.delete("page");
    if (value) next.set(key, value);
    else next.delete(key);
    return `/explore?${next}` as const;
  }
  function submit(event: SubmitEvent & { currentTarget: HTMLFormElement }) {
    event.preventDefault();
    const next = new SvelteURLSearchParams();
    for (const [k, v] of new FormData(event.currentTarget))
      if (typeof v === "string" && v.trim()) next.set(k, v.trim());
    void goto(resolve(`/explore?${next}`));
  }
  function selected(p: Product) {
    return tray.products.some((x) => x.id === p.id);
  }
  const filters = [
    ["maker", "Manufacturers", "NVIDIA, Radxa"],
    ["interfaces", "Required interfaces", "USB, CSI"],
    ["software", "Native software", "Linux, CUDA"],
    ["bundle", "Package", "board"],
    ["country", "Market", "IN"],
    ["currency", "Currency", "INR"],
  ];
  const metrics = [
    ["ram", "Min RAM (GiB)"],
    ["budget", "Max price"],
    ["fps", "Min measured FPS"],
    ["power", "Max typical W"],
  ];
</script>

<svelte:head><title>Hardware explorer | EdgeAtlas</title></svelte:head>
<section class="library">
  <div class="actions">
    <a href={resolve("/explore")}>All hardware</a>
    <a href={resolve("/explore?directory=1")}>Manufacturers</a>
    <a href={resolve("/samples")}>Sample guide</a>
  </div>
  {#if comparing}<Comparison {params} {market} />
  {:else}
    <p class="eyebrow">Published catalogue</p>
    <h1>
      {directory
        ? "Manufacturers"
        : id
          ? (results.data?.products[0]?.model ?? "Product details")
          : "Explore boards"}
    </h1>
    {#if !directory && !id}
      {#key page.url.search}
        <form onsubmit={submit}>
          <label>
            Search hardware<input
              type="search"
              name="q"
              maxlength="200"
              value={get("q")}
              placeholder="Manufacturer, family, alias or part number"
            />
          </label>
          <div class="actions">
            <label>
              Sort <select name="sort" value={request.sort}>
                <option value="name">Name</option><option value="price">
                  Lowest price
                </option><option value="performance">
                  Highest comparable FPS
                </option>
              </select>
            </label>
            <button class="primary">Search</button>
            <a href={resolve("/explore")}>Clear filters</a>
          </div>
          <details open={!!(params.size && !get("page"))}>
            <summary>Filters</summary>
            <p>
              Separate choices with commas. Match any manufacturer or class and
              every interface and software requirement.
            </p>
            <div class="fields">
              {#each filters as f (f[0])}<label>
                  {f[1]}<input
                    name={f[0]}
                    value={get(f[0])}
                    placeholder={f[2]}
                    maxlength="100"
                    pattern={f[0] === "country"
                      ? "[A-Z]{2}"
                      : f[0] === "currency"
                        ? "[A-Z]{3}"
                        : undefined}
                  />
                </label>{/each}
              <label>
                Classes<input
                  name="class"
                  value={request.classes.join(",")}
                  placeholder="sbc, kit, module, accelerator, system"
                />
              </label>
              {#each metrics as f (f[0])}<label>
                  {f[1]}<input
                    name={f[0]}
                    type="number"
                    min="0"
                    step={f[0] === "ram" ? 1 : 0.0001}
                    value={get(f[0]) || undefined}
                  />
                </label>{/each}
              <label>
                <input
                  type="checkbox"
                  name="host"
                  value="yes"
                  checked={request.standalone}
                /> Standalone only
              </label>
            </div>
            <button>Apply filters</button>
          </details>
        </form>
      {/key}
    {/if}
    {#if id && !uuid.test(id)}<p role="alert">Invalid product link.</p>
    {:else if results.isError || results.isPaused}<p role="alert">
        Cannot load hardware. Check your connection or clear filters.
      </p>
      <button onclick={() => results.refetch()}>Retry</button>
    {:else if results.data}
      {const data = $derived(results.data)}
      <div class="row">
        <strong>{data.total} variants</strong><button
          onclick={() => results.refetch()}
        >
          {results.isFetching ? "Refreshing…" : "Refresh"}
        </button>
      </div>
      {#if directory}
        {#each data.makers as maker (maker.name)}<a
            class="guide item"
            href={resolve(`/explore?maker=${encodeURIComponent(maker.name)}`)}
          >
            {maker.name} ({maker.count})
          </a>{:else}<p>No published manufacturers.</p>{/each}
      {:else}
        {#if !id}
          <div class="chips">
            {#each data.classes as c (c.name)}<a
                href={resolve(change("class", c.name))}
              >
                {c.name} ({c.count})
              </a>{/each}
          </div>
          {#if request.sort === "performance"}<p>
              Only a shared measured workload can be ordered. Mixed protocols
              fall back to stable IDs.
            </p>{/if}
        {/if}
        <p>
          {market.country} · {market.currency} · {market.bundle} only. Host, tax and
          shipping costs may be extra.
        </p>
        <div class={["cards", { detail: !!id }]}>
          {#each data.products as p (p.id)}
            {const b = $derived(p.board)}
            {#if b}
              <article>
                <p class="eyebrow">{b.maker} / {b.category}</p>
                {#if !id}<h2>
                    <a
                      href={resolve(
                        `/explore?id=${p.id}&${new SvelteURLSearchParams(market)}`,
                      )}
                    >
                      {p.model}
                    </a>
                  </h2>{/if}
                <p>{b.family} {b.part} · {b.lifecycle}</p>
                <strong>
                  {b.host === "true" ? "Requires host" : "Standalone"}
                </strong>
                <p>{b.compatibility} {b.ai}</p>
                <p>
                  {b.profile} · {b.value
                    ? b.value + " " + b.unit + " (" + b.scope + " peak)"
                    : p.metricState}
                </p>
                {#if b.amount}<a
                    rel="external noreferrer"
                    target="_blank"
                    href={b.offerUrl}
                  >
                    {b.seller} · {b.currency}
                    {b.amount} · {b.observed.slice(0, 10)}
                  </a>{:else}<p>No verified current price</p>{/if}
                <button
                  aria-pressed={selected(p)}
                  onclick={() =>
                    tray.choose({
                      id: p.id,
                      model: [p.model, b.maker, b.part]
                        .filter(Boolean)
                        .join(" · "),
                    })}
                >
                  {selected(p) ? "Remove" : "Add to compare"}
                </button>
                {#if id}
                  <h2>Specifications</h2>
                  <p>
                    Memory · {p.memory
                      .map((x) =>
                        x.value === undefined ? "Unknown" : x.value + " bytes",
                      )
                      .join(", ") || "Unknown"}
                  </p>
                  <p>Interfaces · {p.interfaces.join(", ") || "Unknown"}</p>
                  <p>Native software · {p.software.join(", ") || "Unknown"}</p>
                  <p>
                    Dependencies · {p.dependencies.join(", ") || "Undocumented"}
                  </p>
                  {#each p.modes as mode (mode.id)}
                    <h2>{mode.name} · Firmware {mode.firmware || "unknown"}</h2>
                    {#each mode.readings as r, i (i)}<p>
                        {r.value || r.state}
                        {r.unit} · {r.scope}
                        {r.basis}
                        {r.statistic}
                        {r.precision}
                        {r.sparsity}
                        {r.method}
                        {protocol(r.workload)}
                      </p>{/each}
                  {/each}
                  <h2>References</h2>
                  {#each p.sources as ref, i (i)}<p>
                      <a
                        rel="external noreferrer"
                        target="_blank"
                        href={ref.url}
                      >
                        {ref.path} · {ref.title} · {ref.date.slice(0, 10)}
                      </a>
                    </p>{/each}
                {:else}<p>Source checked {b.retrieved.slice(0, 10)}</p>{/if}
              </article>
            {/if}
          {:else}<p>
              No published matches. Try fewer filters or return to all hardware.
            </p>{/each}
        </div>
        {#if !id}
          <div class="actions">
            {#if current > 1}<a
                class="button"
                href={resolve(change("page", String(current - 1)))}
              >
                Previous
              </a>{/if}
            Page {current}
            {#if data.total > current * 20}<a
                class="button"
                href={resolve(change("page", String(current + 1)))}
              >
                Next
              </a>{/if}
          </div>
        {/if}
      {/if}
      <small>Release {data.releaseId || "pending"}</small>
    {:else}<p>Loading catalogue…</p>{/if}
  {/if}
</section>

<style>
  .library {
    padding-bottom: 6rem;
    overflow-wrap: anywhere;
  }
  .library :global(h1) {
    font-size: clamp(2rem, 5vw, 4rem);
    margin-bottom: 1.4rem;
  }
  .library :global(a) {
    text-decoration: underline;
    text-underline-offset: 4px;
  }
  .cards,
  .fields {
    display: grid;
    grid-template-columns: repeat(auto-fit, minmax(min(100%, 305px), 1fr));
    gap: 1rem;
    margin: 1rem 0;
  }
  .detail {
    display: block;
  }
  article,
  details {
    border: 1px solid var(--line);
    padding: 1.25rem;
    border-radius: 14px;
  }
  article h2 {
    font-size: 1.35rem;
    font-weight: 700;
    margin: 0.8rem 0;
  }
  article p,
  details p,
  .row {
    margin: 0.8rem 0;
    color: var(--sub);
  }
  article button {
    margin: 1rem 0;
  }
  .chips {
    display: flex;
    gap: 1rem;
    flex-wrap: wrap;
    margin: 1rem 0;
  }
  summary,
  label {
    font-weight: 600;
    cursor: pointer;
  }
  input:not([type="checkbox"]),
  select {
    max-width: 100%;
    padding: 0.65rem;
    background: var(--soft);
    border: 1px solid var(--line);
    border-radius: 8px;
  }
  .fields input:not([type="checkbox"]) {
    width: 100%;
    display: block;
  }
</style>
