<script lang="ts">
  import { resolve } from "$app/paths";
  import "./style.css";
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
  const nav = [
    ["/", "Home"],
    ["/explore", "Explore"],
    ["/find", "Find a board"],
    ["/account", "Account"],
  ] as const;
  let dialog: Dialog;
  let dark = $state(false);
  onMount(() => {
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
        <GitCompare size={18} />Compare <span>{tray.selected.length}</span>
      </button>
    </div>
  </div>
</header>
<QueryClientProvider {client}>
  <main class="wrap" id="content" tabindex="-1">{@render children()}</main>
</QueryClientProvider>
<Dialog title="Comparison tray" bind:this={dialog}>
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
  {:else}<p>Select a sample model to add it here.</p>
    <a
      class="button primary"
      href={resolve("/explore")}
      onclick={() => dialog.close()}
    >
      Explore boards
    </a>{/if}
</Dialog>
<div class="toast" role="status">{tray.message}</div>
