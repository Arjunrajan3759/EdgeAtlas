<script lang="ts">
  import { resolve } from "$app/paths";
  import { createQuery } from "@tanstack/svelte-query";
  import { clients } from "$lib/api/client";
  import type { Reference } from "$lib/generated/edgeatlas/v1/foundation_pb";
  import type { MessageInitShape } from "@bufbuild/protobuf";
  import type { EvaluateRequestSchema } from "$lib/generated/edgeatlas/v1/foundation_pb";
  import { classes } from "$lib/hardware";
  import ArrowRight from "@lucide/svelte/icons/arrow-right";

  const weights = [
    ["Performance", 30],
    ["Efficiency", 25],
    ["Affordability", 20],
    ["Memory", 15],
    ["Software fit", 10],
  ] as const;
  const amounts = [
    ["minimumSpeed", "Minimum throughput"],
    ["maximumWatts", "Maximum enforced power (W)"],
    ["minimumPrice", "Minimum price"],
    ["budget", "Budget"],
    ["ram", "Minimum memory (GiB)"],
  ];
  const fields = [
    ["pool", "Memory pool", "ram"],
    ["precision", "Precision", "INT8"],
    ["sparsity", "Sparsity", "dense"],
    ["workload", "Benchmark model", "Model name"],
    ["interfaces", "Required interfaces", "USB, CSI"],
    ["native", "Required native software", "Linux, CUDA"],
    ["preferred", "Preferred software", "TensorRT"],
    ["host", "Host model", "Model or variant ID"],
    ["connector", "Host connector", "M.2"],
    ["protocol", "Host protocol", "PCIe"],
    ["country", "Country code", "IN"],
    ["currency", "Currency", "INR"],
    ["bundle", "Package", "board"],
  ];
  type Input = Omit<
    MessageInitShape<typeof EvaluateRequestSchema>,
    "$typeName" | "$unknown"
  >;
  let criteria = $state.raw<Input>();
  let attempt = $state(0);
  let index = $state(1);
  let release = $state("");
  let error = $state("");
  const results = createQuery(() => {
    const args = {
      ...criteria,
      page: { number: index, size: 20 },
      releaseId: release,
    };
    return {
      queryKey: [
        "released",
        "evaluate",
        attempt,
        JSON.stringify(args, (_, v) => (typeof v === "bigint" ? String(v) : v)),
      ],
      enabled: !!criteria,
      staleTime: 0,
      queryFn: ({ signal }) =>
        clients().recommendations.evaluate(args, { signal }),
    };
  });
  let data = $derived(results.data);
  function reset() {
    criteria = undefined;
    error = "";
    index = 1;
    release = "";
  }
  function submit(e: SubmitEvent & { currentTarget: HTMLFormElement }) {
    e.preventDefault();
    const form = new FormData(e.currentTarget);
    const get = (s: string) => String(form.get(s) ?? "").trim();
    const list = (s: string) =>
      get(s)
        .split(",")
        .map((x) => x.trim())
        .filter(Boolean);
    const [performance, efficiency, affordability, memory, software] =
      weights.map(([key]) => Number(get(key)));
    reset();
    if (!(performance + efficiency + affordability + memory + software)) {
      error = "Give at least one preference a positive weight.";
      return;
    }
    if (
      get("minimumPrice") &&
      get("budget") &&
      Number(get("minimumPrice")) > Number(get("budget"))
    ) {
      error = "Minimum price exceeds the budget.";
      return;
    }
    const host = get("host"),
      connector = get("connector"),
      protocol = get("protocol");
    if (
      (host || connector || protocol) &&
      (!host || !connector || !protocol || form.has("standalone"))
    ) {
      error =
        "Specify all three host fields or clear them for standalone operation.";
      return;
    }
    attempt++;
    criteria = {
      version: 1,
      weights: { performance, efficiency, affordability, memory, software },
      country: get("country").toUpperCase(),
      currency: get("currency").toUpperCase(),
      bundle: get("bundle"),
      budget: get("budget"),
      minimumPrice: get("minimumPrice"),
      minimumBytes: get("ram") ? BigInt(get("ram")) * 1073741824n : undefined,
      pool: get("pool"),
      unit: get("unit"),
      scope: get("scope"),
      precision: get("precision"),
      sparsity: get("sparsity"),
      workload: get("workload"),
      minimumSpeed: get("minimumSpeed"),
      maximumWatts: get("maximumWatts"),
      standalone: form.has("standalone"),
      host,
      connector,
      protocol,
      interfaces: list("interfaces"),
      nativeSoftware: list("native"),
      preferredSoftware: list("preferred"),
      allowConversion: form.has("conversion"),
      includeDiscontinued: form.has("discontinued"),
    };
  }
  function move(page: number) {
    release = data?.releaseId ?? "";
    index = page;
  }
</script>

<svelte:head><title>Find a board | EdgeAtlas</title></svelte:head>
<section class="page">
  <p class="eyebrow">Recommendation tool</p>
  <h1>Find a board</h1>
  <p class="intro">
    Set the requirements every board must meet. Then choose how to rank
    confirmed matches.
  </p>
  <form onsubmit={submit} onreset={reset}>
    <fieldset>
      <legend>Requirements</legend>
      <div class="inputs">
        <label>
          Performance measure<select name="unit">
            <option value="FPS">Measured FPS</option><option value="TOPS">
              Advertised peak TOPS
            </option>
          </select>
        </label>
        <label>
          Measurement scope<select name="scope">
            <option value="board">Board</option><option value="chip">
              Chip
            </option><option value="system">System</option>
          </select>
        </label>
        {#each amounts as f (f[0])}<label>
            {f[1]}<input
              name={f[0]}
              type="number"
              min="0"
              max={f[0] === "ram" ? 100000000 : undefined}
              step={f[0] === "ram" ? 1 : "any"}
              placeholder="No limit"
            />
          </label>{/each}
      </div>
      <label>
        <input name="standalone" type="checkbox" /> Require standalone operation
      </label>
      <p>
        Prices use fresh in-stock offers in the selected market. Defaults are
        India, INR and board only. Host, tax and shipping costs may be extra.
      </p>
    </fieldset>
    <details>
      <summary>Compatibility, operating conditions and market</summary>
      <p>
        Separate interface and software names with commas. A supplied host needs
        a matching connector, electrical protocol and documented support.
      </p>
      <div class="inputs">
        {#each fields as f (f[0])}<label>
            {f[1]}<input name={f[0]} placeholder={f[2]} maxlength="100" />
          </label>{/each}
      </div>
      <label>
        <input name="conversion" type="checkbox" /> Give partial credit for documented
        conversions in preferred software
      </label>
      <label>
        <input name="discontinued" type="checkbox" /> Include discontinued variants
      </label>
    </details>
    <fieldset>
      <legend>Preferences</legend>
      <p>
        Choose weights from 0 to 100. Zero disables a preference. Available
        weights adjust to total 100%.
      </p>
      <div class="inputs weights">
        {#each weights as w (w[0])}<label>
            {w[0]}<input
              type="number"
              name={w[0]}
              min="0"
              max="100"
              step="any"
              defaultValue={String(w[1])}
              required
            />
          </label>{/each}
      </div>
    </fieldset>
    {#if error}<p role="alert">{error}</p>{/if}
    <div class="actions">
      <button class="primary" type="submit">Evaluate boards</button><button
        type="reset"
      >
        Reset
      </button>
    </div>
  </form>
  {#snippet citations(refs: Reference[])}
    {#each refs as ref, i (i)}
      <a href={ref.url} target="_blank" rel="external noreferrer">
        {ref.title} · {ref.path} · {ref.date.slice(0, 10)}
      </a>
    {/each}
  {/snippet}
  {#if criteria}
    <section aria-live="polite" class="results">
      {#if results.isError || results.isPaused}
        <p role="alert">
          Unable to evaluate. Check your connection and input values. If the
          release changed, evaluate again from the first page.
        </p>
        <button onclick={() => results.refetch()}>Retry</button>
      {:else if !data}<p>Checking requirements…</p>
      {:else}
        <h2>Results</h2>
        <small>
          Scoring v{data.version} · Release {data.releaseId || "unavailable"} · {new Date(
            Number(data.evaluatedAt?.seconds ?? 0) * 1000,
          ).toISOString()}
        </small>
        <p>
          Scores are relative to these confirmed profiles. Changes to
          requirements, evidence or rules can change the order.
        </p>
        {#if !data.groups[0]?.total}<p>
            <strong>No confirmed matches.</strong> Review missing evidence and failed
            limits below. Edit a requirement above to try again. No constraints were
            relaxed.
          </p>
        {:else if !data.criteria.some((c) => c.relativeWeight)}<p>
            Unranked matches. No weighted criterion distinguishes the confirmed
            profiles.
          </p>{/if}
        <ul>
          {#each data.criteria as c (c.name)}<li>
              <strong>{c.name}</strong> · {c.inactiveReason ||
                "Active weight " +
                  c.relativeWeight +
                  " · range " +
                  c.minimum +
                  " to " +
                  c.maximum}
            </li>{/each}
        </ul>
        {#each data.groups as group (group.status)}
          <h2>{group.status} ({group.total})</h2>
          {#each group.items as item (item.id)}
            <article>
              <p class="eyebrow">{item.maker}</p>
              <h3>
                <a href={resolve(`/explore?id=${item.id}`)}>{item.model}</a>
              </h3>
              {#if group.status === "Confirmed"}
                <strong>
                  {item.displayScore
                    ? item.displayScore + " / 100"
                    : "Unranked"} · {item.modes.find(
                    (m) => m.id === item.profileId,
                  )?.name || "Unknown mode"}
                </strong>
                {#if item.advantage}<p>Advantage · {item.advantage}</p>{/if}
                {#if item.tradeOff}<p>Trade-off · {item.tradeOff}</p>{/if}
                <details>
                  <summary>Score breakdown and evidence</summary>
                  {#each item.contributions as m (m.name)}
                    <p>
                      <strong>{m.name}</strong> · {m.original} · {m.points
                        ? m.points + " points"
                        : "Inactive"}
                    </p>
                    {@render citations(m.evidence)}
                  {/each}
                  {#if item.basis}<p>Benchmark protocol · {item.basis}</p>{/if}
                </details>
              {/if}
              {#each item.modes as mode (mode.id)}
                <details open={mode.status !== "Confirmed"}>
                  <summary>{mode.name} · {mode.status}</summary>
                  {#each mode.decisions as check, i (i)}
                    <p>
                      <strong>{check.requirement}</strong> · {check.status} · {check.detail}
                    </p>
                    {@render citations(check.evidence)}
                  {/each}
                </details>
              {/each}
              {#if item.source}{@render citations([item.source])}{/if}
            </article>
          {:else}{#if group.total}<p>
                No more results on this page.
              </p>{/if}{/each}
        {/each}
        <div class="actions">
          {#if index > 1}<button onclick={() => move(index - 1)}>
              Previous results
            </button>{/if}
          Page {index}
          {#if data.groups.some((g) => g.total > index * 20)}<button
              onclick={() => move(index + 1)}
            >
              Next results
            </button>{/if}
        </div>
      {/if}
    </section>
  {/if}
  <h2>Browse by hardware class</h2>
  {#each classes as item (item.id)}
    <a class="guide item" href={resolve(`/explore?class=${item.slug}`)}>
      <item.icon />
      <div>
        <strong>{item.name}</strong>
        <p>{item.purpose}</p>
      </div>
      <ArrowRight />
    </a>
  {/each}
</section>

<style>
  fieldset,
  article,
  details {
    min-width: 0;
    border: 1px solid var(--line);
    border-radius: 12px;
    padding: 1rem;
    margin: 1rem 0;
  }
  fieldset,
  article {
    padding: clamp(0.9rem, 3vw, 1.6rem);
  }
  .inputs {
    display: grid;
    grid-template-columns: repeat(auto-fit, minmax(min(100%, 215px), 1fr));
    gap: 1rem;
    margin: 0.75rem 0;
  }
  .weights {
    grid-template-columns: repeat(auto-fit, minmax(min(100%, 124px), 1fr));
  }
  label {
    font-size: 0.92rem;
    display: block;
    font-weight: 600;
    margin: 0.3rem 0;
  }
  input:not([type="checkbox"]),
  select {
    display: block;
    width: 100%;
    background: var(--soft);
    border: 1px solid var(--line);
    border-radius: 7px;
    padding: 0.7rem;
    margin-top: 0.4rem;
  }
  input[type="checkbox"] {
    accent-color: var(--ink);
  }
  summary {
    cursor: pointer;
    font-weight: 600;
  }
  p:not(.intro, .eyebrow),
  li,
  small {
    color: var(--sub);
    margin: 0.65rem 0;
  }
  .results {
    overflow-wrap: anywhere;
  }
  .results a {
    display: block;
    text-decoration: underline;
    text-underline-offset: 3px;
  }
  h2 {
    font-size: 1.65rem;
    margin-top: 2rem;
  }
  h3,
  legend {
    font-size: 1.2rem;
    font-weight: 700;
  }
</style>
