<script lang="ts">
  import { resolve } from "$app/paths";
  import { page } from "$app/state";
  import { goto } from "$app/navigation";
  import SlidersHorizontal from "@lucide/svelte/icons/sliders-horizontal";
  import ArrowUpRight from "@lucide/svelte/icons/arrow-up-right";
  import Dialog from "$lib/components/ui/Dialog.svelte";
  import Selection from "$lib/components/ui/Selection.svelte";
  import { classes, detail } from "$lib/hardware";
  let filters: Dialog;
  let current = $derived(page.url.searchParams.get("class") ?? "");
  let selected = $state("");
  let term = $state("");
  let matches = $derived(
    classes
      .map((item, index) => ({ ...item, index }))
      .filter(
        (item) =>
          (!current || item.slug === current) &&
          ("model " + (item.index + 1) + " " + item.name)
            .toLowerCase()
            .includes(term.trim().toLowerCase()),
      ),
  );
</script>

<svelte:head><title>Explore | EdgeAtlas</title></svelte:head>
<section class="page">
  <p class="eyebrow">Catalogue preview</p>
  <h1>Explore boards</h1>
  <a class="button primary" href={resolve("/catalogue")}>
    View published catalogue
  </a>
  <p class="intro">
    These five synthetic models illustrate the hardware classes. They are not
    products for sale.
  </p>
  <div class="search">
    <label>
      Search samples<input
        type="search"
        placeholder="Model or hardware class"
        bind:value={term}
      />
    </label>
    <button
      onclick={() => {
        selected = current;
        filters.open();
      }}
    >
      <SlidersHorizontal size={17} />Filters{current ? " (1)" : ""}
    </button>
  </div>
  <div class="row">
    <p aria-live="polite">
      {matches.length}
      {matches.length === 1 ? "sample" : "samples"}
    </p>
    {#if current || term}<button
        class="plain"
        onclick={() => {
          term = "";
          goto(resolve("/explore"));
        }}
      >
        Clear filters
      </button>{/if}
  </div>
  {#each matches as item (item.id)}
    <div class="row item">
      <a class="sample" href={resolve(detail(item.index))}>
        <item.icon />
        <div>
          Model {item.index + 1}
          <p>{item.name}</p>
        </div>
        <ArrowUpRight size={16} />
      </a>
      <Selection index={item.index} />
    </div>
  {:else}<p class="notice">
      No samples match. Try another search or clear filters.
    </p>{/each}
</section>
<Dialog bind:this={filters} drawer title="Filters">
  <form
    onsubmit={(event) => {
      event.preventDefault();
      filters.close();
      goto(resolve(selected ? `/explore?class=${selected}` : "/explore"), {
        keepFocus: true,
      });
    }}
  >
    <fieldset>
      <legend>Hardware class</legend>
      <label>
        <input type="radio" bind:group={selected} value="" />All classes
      </label>
      {#each classes as item (item.id)}<label>
          <input
            type="radio"
            bind:group={selected}
            value={item.slug}
          />{item.name}
        </label>{/each}
    </fieldset>
    <button class="primary">Apply filters</button>
  </form>
</Dialog>
