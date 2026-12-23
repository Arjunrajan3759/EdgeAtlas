<script lang="ts">
  import { resolve } from "$app/paths";
  import "./style.css";
  import { SvelteURLSearchParams } from "svelte/reactivity";
  import { onMount, setContext } from "svelte";
  import { page } from "$app/state";
  import { QueryClient, QueryClientProvider } from "@tanstack/svelte-query";
  import Moon from "@lucide/svelte/icons/moon";
  import Sun from "@lucide/svelte/icons/sun";
  import GitCompare from "@lucide/svelte/icons/git-compare";
  import X from "@lucide/svelte/icons/x";
  import Dialog from "$lib/components/ui/Dialog.svelte";
  import { Tray } from "$lib/stores/tray.svelte";
  import { classes, detail } from "$lib/hardware";
  let { children } = $props();
  const client = new QueryClient({
    defaultOptions: {
      queries: { retry: false, staleTime: 900000, gcTime: 1800000 },
    },
  });
  const tray = setContext("tray", new Tray());
  let selectionMarket = $derived.by(() => {
    const query = new SvelteURLSearchParams(
      ["country", "currency", "bundle"].flatMap((key) => {
        const value = page.url.searchParams.get(key);
        return value ? [[key, value] as [string, string]] : [];
      }),
    );
    return query.size ? "&" + query : "";
  });
  const nav = [
    ["/", "Home"],
    ["/explore", "Explore"],
    ["/find", "Find a board"],
    ["/account", "Account"],
  ] as const;
  let dialog: Dialog;
  let replace: Dialog;
  $effect(() => {
    if (tray.pending) replace.open();
  });
  $effect(() => {
    if (loaded) {
      try {
        if (tray.products.length)
          sessionStorage.setItem("publicTray", JSON.stringify(tray.products));
        else sessionStorage.removeItem("publicTray");
      } catch {
        /*optional*/
      }
    }
  });
  let loaded = $state(false);
  let dark = $state(false);
  onMount(() => {
    try {
      const saved = JSON.parse(sessionStorage.getItem("publicTray") ?? "[]");
      if (
        Array.isArray(saved) &&
        saved.length <= 4 &&
        new Set(saved.map((x) => x.id)).size === saved.length &&
        saved.every(
          (x) => typeof x.model === "string" && /^[a-f0-9-]{36}$/.test(x.id),
        )
      )
        tray.products = saved;
    } catch {
      /*optional*/
    }
    loaded = true;
    dark = document.documentElement.dataset.theme === "dark";
    const updates = new BroadcastChannel("catalogue");
    updates.onmessage = () => {
      void client.invalidateQueries({ queryKey: ["variant"] });
      void client.invalidateQueries({ queryKey: ["released"] });
    };
    return () => {
      updates.close();
      clearTimeout(tray.timer);
    };
  });
  function switchTheme() {
    dark = !dark;
    const theme = dark ? "dark" : "light";
    document.documentElement.dataset.theme = theme;
    try {
      localStorage.setItem("theme", theme);
    } catch {
      /* preferences may be disabled */
    }
  }
</script>

<a class="skip" href="#content">Skip to content</a>
<header>
  <div class="wrap header">
    <a href={resolve("/")} aria-label="EdgeAtlas home" class="brand">
      <svg
        aria-hidden="true"
        width="34"
        height="28"
        viewBox="0 0 34 28"
        fill="currentColor"
      >
        <path d="M0 25 13 2h6L6 25Zm10 0L23 2h6L16 25Zm10 0 7-13 7 13Z" />
      </svg>EdgeAtlas
    </a>
    <nav aria-label="Main">
      {#each nav as item (item[0])}
        <a
          href={resolve(
            item[0] === "/account" &&
              ["/explore", "/find"].includes(page.url.pathname)
              ? `/account?return=${encodeURIComponent(page.url.pathname)}`
              : item[0],
          )}
          aria-current={page.url.pathname === item[0] ? "page" : undefined}
        >
          {item[1]}
        </a>
      {/each}
    </nav>
    <div class="tools">
      <button
        class="icon"
        aria-label={dark ? "Use light theme" : "Use dark theme"}
        onclick={switchTheme}
      >
        {#if dark}<Sun />{:else}<Moon />{/if}
      </button>
      <button class="tray" onclick={() => dialog.open()}>
        <GitCompare size={18} />Compare
        <span>{tray.products.length || tray.selected.length}</span>
      </button>
    </div>
  </div>
</header>
<QueryClientProvider {client}>
  <main class="wrap" id="content" tabindex="-1">{@render children()}</main>
</QueryClientProvider>
<Dialog title="Comparison tray" bind:this={dialog}>
  {#if tray.products.length}
    {#each tray.products as product (product.id)}
      <div class="row item">
        <a
          href={resolve(`/explore?id=${product.id}`)}
          onclick={() => dialog.close()}
        >
          {product.model}
        </a>
        <button
          aria-label={"Remove " + product.model}
          onclick={() => tray.choose(product)}
        >
          Remove
        </button>
      </div>
    {/each}
    {#if tray.products.length >= 2}
      <a
        class="button primary"
        href={resolve(
          `/explore?compare=${tray.products.map((p) => p.id).join(",")}${selectionMarket}`,
        )}
        onclick={() => dialog.close()}
      >
        Compare selected
      </a>
    {:else}<p>Choose at least two published variants.</p>{/if}
    <button onclick={() => (tray.products = [])}>Clear selection</button>
  {/if}
  {#if tray.selected.length}
    <p>Preview selection &middot; Up to four models</p>
    {#each tray.selected as i (i)}
      <div class="row item">
        <a href={resolve(detail(i))} onclick={() => dialog.close()}>
          Model {i + 1} &middot; {classes[i].name}
        </a>
        <button
          class="icon"
          aria-label={"Remove Model " + (i + 1)}
          onclick={() => tray.toggle(i)}
        >
          <X />
        </button>
      </div>
    {/each}
    <button
      onclick={() => {
        tray.selected = [];
        tray.notify("Selection cleared");
      }}
    >
      Clear all
    </button>
  {:else if !tray.products.length}<p>Select two to four published variants.</p>
    <a
      class="button primary"
      href={resolve("/explore")}
      onclick={() => dialog.close()}
    >
      Explore boards
    </a>{/if}
</Dialog>
<Dialog title="Replace a board" bind:this={replace}>
  {#if tray.pending}<p>
      Choose which selection to replace with {tray.pending.model}.
    </p>
    {#each tray.products as p, i (p.id)}
      <button
        onclick={() => {
          if (tray.pending) tray.products[i] = tray.pending;
          tray.pending = null;
          replace.close();
        }}
      >
        Replace {p.model}
      </button>
    {/each}{/if}
</Dialog>
<div class="toast" role="status">{tray.message}</div>
