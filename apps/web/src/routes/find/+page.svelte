<script lang="ts">
  import { resolve } from "$app/paths";
  import { classes } from "$lib/hardware";
  import ArrowRight from "@lucide/svelte/icons/arrow-right";
</script>

<svelte:head><title>Find a board | EdgeAtlas</title></svelte:head>
<section class="page">
  <p class="eyebrow">Hardware guide</p>
  <h1>Find a board</h1>
  <p class="intro">
    Choose the closest use case to explore published hardware in that class.
  </p>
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
